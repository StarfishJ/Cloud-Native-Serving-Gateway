package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"errors"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"cloud-native-serving-gateway/internal/config"
	"cloud-native-serving-gateway/internal/database"
	"cloud-native-serving-gateway/internal/embeddings"
	"cloud-native-serving-gateway/internal/kafka"
	"cloud-native-serving-gateway/internal/models"

	kafkago "github.com/segmentio/kafka-go"
)

const (
	maxRetries      = 3
	dlqTopic        = "document-index-dlq"
	chunkSize       = 1000 // 每个 chunk 的最大字符数
	chunkOverlap    = 200  // chunk 之间的重叠字符数
)

var (
	embeddingsClient *embeddings.Client
	// 每分钟处理文档计数器（原子操作，便于做简单 QPS 统计）
	processedDocuments uint64
)

func main() {
	// load configuration
	cfg := config.Load()

	// initialize database connection
	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// initialize embeddings client
	var err error
	embeddingsClient, err = embeddings.NewClient(cfg.Embeddings.Address)
	if err != nil {
		log.Fatalf("Failed to initialize embeddings client: %v", err)
	}
	defer embeddingsClient.Close()

	log.Printf("Connected to embeddings service at %s", cfg.Embeddings.Address)

	// create Kafka reader (consumer)
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:  cfg.Kafka.Brokers,
		Topic:    cfg.Kafka.Topic,
		GroupID:  "document-worker-group",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Println("Worker started, waiting for messages...")

	// handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动一个后台协程，定期输出简单的统计日志（每分钟一次）
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// 读取并清空计数器
				count := atomic.SwapUint64(&processedDocuments, 0)
				log.Printf("[stats] processed %d documents in the last minute", count)
			}
		}
	}()

	go func() {
		<-sigChan
		log.Println("Shutting down worker...")
		cancel()
	}()

	// consume messages
	for {
		select {
		case <-ctx.Done():
			log.Println("Worker stopped")
			return
		default:
			// read message with timeout
			msgCtx, msgCancel := context.WithTimeout(ctx, 5*time.Second)
			message, err := reader.ReadMessage(msgCtx)
			msgCancel()

			if err != nil {
				// 1. 常见的超时/取消，不再打印日志，避免刷屏
				if err == context.DeadlineExceeded || err == context.Canceled {
					continue
				}

				// 2. Kafka 暂时不可用的错误，打印简短告警
				if errors.Is(err, context.DeadlineExceeded) {
					// 上面已经处理过，这里只是防御性分支
					continue
				}

				// 3. 其他错误保留原有日志
				log.Printf("Error reading message from Kafka: %v", err)
				continue
			}

			// process message
			if err := processMessage(ctx, message); err != nil {
				log.Printf("Failed to process message: %v", err)
			}
		}
	}
}

// processMessage process a single Kafka message
func processMessage(ctx context.Context, msg kafkago.Message) error {
	// parse message
	var indexMsg kafka.IndexMessage
	if err := json.Unmarshal(msg.Value, &indexMsg); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	log.Printf("Processing message: event_id=%s, document_id=%d", indexMsg.EventID, indexMsg.DocumentID)

	// check idempotency (check if event already processed)
	var eventLog models.EventLog
	result := database.DB.Where("event_id = ?", indexMsg.EventID).First(&eventLog)

	if result.Error == nil {
		// event already processed
		if eventLog.Status == "PROCESSED" {
			log.Printf("Event already processed: event_id=%s", indexMsg.EventID)
			return nil
		}
		// event failed before, check retry count
		if eventLog.RetryCount >= maxRetries {
			log.Printf("Event exceeded max retries, sending to DLQ: event_id=%s", indexMsg.EventID)
			return sendToDLQ(ctx, indexMsg)
		}
		// increment retry count
		eventLog.RetryCount++
	} else {
		// new event, create event log
		eventLog = models.EventLog{
			EventID:    indexMsg.EventID,
			DocumentID: indexMsg.DocumentID,
			Status:     "PROCESSING",
			RetryCount: 0,
		}
	}

	// update document status to PROCESSING
	if err := database.DB.Model(&models.Document{}).
		Where("id = ?", indexMsg.DocumentID).
		Update("status", models.StatusProcessing).Error; err != nil {
		return fmt.Errorf("failed to update document status: %w", err)
	}

	// process document (chunking, embedding, etc.)
	if err := processDocument(ctx, indexMsg); err != nil {
		// processing failed
		now := time.Now()
		eventLog.Status = "FAILED"
		eventLog.ErrorMsg = err.Error()
		eventLog.ProcessedAt = &now
		database.DB.Save(&eventLog)

		// update document status to FAILED
		database.DB.Model(&models.Document{}).
			Where("id = ?", indexMsg.DocumentID).
			Update("status", models.StatusFailed)

		// if retry count exceeded, send to DLQ
		if eventLog.RetryCount >= maxRetries {
			return sendToDLQ(ctx, indexMsg)
		}

		return fmt.Errorf("failed to process document: %w", err)
	}

	// processing succeeded
	now := time.Now()
	eventLog.Status = "PROCESSED"
	eventLog.ProcessedAt = &now
	database.DB.Save(&eventLog)

	// update document status to READY
	if err := database.DB.Model(&models.Document{}).
		Where("id = ?", indexMsg.DocumentID).
		Update("status", models.StatusReady).Error; err != nil {
		return fmt.Errorf("failed to update document status: %w", err)
	}

	log.Printf("Successfully processed: event_id=%s, document_id=%d", indexMsg.EventID, indexMsg.DocumentID)

	// 统计：成功处理一个文档
	atomic.AddUint64(&processedDocuments, 1)
	return nil
}

// processDocument process document content (chunking, embedding, etc.)
func processDocument(ctx context.Context, msg kafka.IndexMessage) error {
	// 1. Chunk document content
	chunks := chunkText(msg.Content, chunkSize, chunkOverlap)
	
	log.Printf("Document %d: split into %d chunks", msg.DocumentID, len(chunks))

	// 2. Generate embeddings for each chunk and save to database
	for i, chunkText := range chunks {
		// 创建带超时的上下文（避免 gRPC 调用卡住）
		embedCtx, embedCancel := context.WithTimeout(ctx, 30*time.Second)
		
		// 调用 gRPC 服务生成向量
		embedding, dimension, err := embeddingsClient.GenerateEmbedding(embedCtx, chunkText)
		embedCancel()
		
		if err != nil {
			return fmt.Errorf("failed to generate embedding for chunk %d: %w", i, err)
		}

		log.Printf("Generated embedding for chunk %d: dimension=%d", i, dimension)

		// 将向量转换为 JSON 字符串（用于存储到数据库）
		embeddingJSON, err := embeddings.EmbeddingToJSON(embedding)
		if err != nil {
			return fmt.Errorf("failed to convert embedding to JSON: %w", err)
		}

		// 3. Save chunk to database
		chunk := models.Chunk{
			DocumentID: msg.DocumentID,
			Content:    chunkText,
			ChunkIndex: i,
			Embedding:  embeddingJSON,
		}

		if err := database.DB.WithContext(ctx).Create(&chunk).Error; err != nil {
			return fmt.Errorf("failed to create chunk %d: %w", i, err)
		}

		log.Printf("Saved chunk %d to database", i)
	}

	return nil
}

// chunkText 将文本分割成 chunks（带重叠）
func chunkText(text string, size int, overlap int) []string {
	if len(text) <= size {
		return []string{text}
	}

	var chunks []string
	start := 0

	for start < len(text) {
		end := start + size
		if end > len(text) {
			end = len(text)
		}

		chunk := text[start:end]
		chunks = append(chunks, strings.TrimSpace(chunk))

		if end >= len(text) {
			break
		}

		// 移动到下一个 chunk（考虑重叠）
		start = end - overlap
		if start < 0 {
			start = 0
		}
	}

	return chunks
}

// sendToDLQ send message to Dead Letter Queue
func sendToDLQ(ctx context.Context, msg kafka.IndexMessage) error {
	// get Kafka brokers from config
	cfg := config.Load()
	
	// create DLQ writer
	dlqWriter := &kafkago.Writer{
		Addr:     kafkago.TCP(cfg.Kafka.Brokers...),
		Topic:    dlqTopic,
		Balancer: &kafkago.LeastBytes{},
	}
	defer dlqWriter.Close()

	// serialize message
	msgJSON, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal DLQ message: %w", err)
	}

	// send to DLQ
	if err := dlqWriter.WriteMessages(ctx, kafkago.Message{
		Key:   []byte(msg.EventID),
		Value: msgJSON,
	}); err != nil {
		return fmt.Errorf("failed to send to DLQ: %w", err)
	}

	log.Printf("Sent to DLQ: event_id=%s", msg.EventID)
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

