package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"cloud-native-serving-gateway/internal/config"

	"github.com/segmentio/kafka-go"
)

var writer *kafka.Writer

// Init initialize Kafka producer
func Init(cfg *config.Config) error {
	writer = &kafka.Writer{
		Addr:         kafka.TCP(cfg.Kafka.Brokers...),
		Topic:        cfg.Kafka.Topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne, // wait for leader acknowledgment
		Async:        false,            // synchronous writes
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Kafka producer initialized successfully")
	return nil
}

// IndexMessage document indexing message format
type IndexMessage struct {
	EventID    string    `json:"event_id"`
	DocumentID uint      `json:"document_id"`
	Content    string    `json:"content"`
	Timestamp  time.Time `json:"timestamp"`
}

// SendIndexMessage send document indexing message to Kafka
func SendIndexMessage(ctx context.Context, eventID string, documentID uint, content string) error {
	if writer == nil {
		return fmt.Errorf("kafka writer not initialized")
	}

	message := IndexMessage{
		EventID:    eventID,
		DocumentID: documentID,
		Content:    content,
		Timestamp:  time.Now(),
	}

	// serialize message to JSON
	messageJSON, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// send message to Kafka
	err = writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(eventID), // use event_id as key for partitioning
		Value: messageJSON,
		Headers: []kafka.Header{
			{Key: "event_id", Value: []byte(eventID)},
			{Key: "document_id", Value: []byte(fmt.Sprintf("%d", documentID))},
		},
	})

	if err != nil {
		return fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	log.Printf("Sent index message: event_id=%s, document_id=%d", eventID, documentID)
	return nil
}

// Close close Kafka writer
func Close() error {
	if writer != nil {
		return writer.Close()
	}
	return nil
}

