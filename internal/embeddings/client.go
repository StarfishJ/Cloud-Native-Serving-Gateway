package embeddings

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"cloud-native-serving-gateway/api/proto/embeddings"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Client gRPC 客户端封装
type Client struct {
	client embeddings.EmbeddingsServiceClient
	conn   *grpc.ClientConn
}

// NewClient 创建新的 Embeddings 客户端
func NewClient(address string) (*Client, error) {
	// 连接到 gRPC 服务
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // 开发环境使用 insecure，生产环境应该使用 TLS
		grpc.WithTimeout(10*time.Second),                        // 连接超时
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to embeddings service: %w", err)
	}

	client := embeddings.NewEmbeddingsServiceClient(conn)

	log.Printf("Connected to embeddings service at %s", address)

	return &Client{
		client: client,
		conn:   conn,
	}, nil
}

// GenerateEmbedding 生成嵌入向量
func (c *Client) GenerateEmbedding(ctx context.Context, text string) ([]float32, int32, error) {
	// 调用 gRPC 服务
	resp, err := c.client.GenerateEmbedding(ctx, &embeddings.EmbeddingRequest{
		Text: text,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to generate embedding: %w", err)
	}

	return resp.Embedding, resp.Dimension, nil
}

// Close 关闭连接
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// EmbeddingToJSON 将 float32 数组转换为 JSON 字符串（用于存储到数据库）
func EmbeddingToJSON(embedding []float32) (string, error) {
	data, err := json.Marshal(embedding)
	if err != nil {
		return "", fmt.Errorf("failed to marshal embedding: %w", err)
	}
	return string(data), nil
}

// EmbeddingFromJSON 从 JSON 字符串解析 float32 数组（从数据库读取）
func EmbeddingFromJSON(jsonStr string) ([]float32, error) {
	var embedding []float32
	if err := json.Unmarshal([]byte(jsonStr), &embedding); err != nil {
		return nil, fmt.Errorf("failed to unmarshal embedding: %w", err)
	}
	return embedding, nil
}

