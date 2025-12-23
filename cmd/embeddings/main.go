package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"cloud-native-serving-gateway/api/proto/embeddings"
	"google.golang.org/grpc"
)

// embeddingsServer 实现 EmbeddingsServiceServer 接口
type embeddingsServer struct {
	// 嵌入 UnimplementedEmbeddingsServiceServer 以保持向前兼容
	embeddings.UnimplementedEmbeddingsServiceServer
}

// GenerateEmbedding 生成嵌入向量
// 这是我们要实现的核心方法
func (s *embeddingsServer) GenerateEmbedding(ctx context.Context, req *embeddings.EmbeddingRequest) (*embeddings.EmbeddingResponse, error) {
	log.Printf("收到生成向量请求: text=%s", req.Text)

	// TODO: 这里应该调用真实的嵌入模型（如 OpenAI、本地模型等）
	// 目前使用模拟数据作为演示
	
	// 生成一个简单的模拟向量（1536 维度，类似 OpenAI embedding）
	dimension := 1536
	embedding := make([]float32, dimension)
	
	// 简单的模拟：基于文本长度生成不同的值
	textLen := len(req.Text)
	for i := 0; i < dimension; i++ {
		embedding[i] = float32((textLen+i)%100) / 100.0
	}

	log.Printf("生成向量成功: dimension=%d", dimension)

	return &embeddings.EmbeddingResponse{
		Embedding: embedding,
		Dimension: int32(dimension),
	}, nil
}

func main() {
	// gRPC 服务监听端口
	port := os.Getenv("EMBEDDINGS_PORT")
	if port == "" {
		port = "50051" // gRPC 默认端口
	}

	// 创建 TCP 监听器
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("无法监听端口 %s: %v", port, err)
	}

	// 创建 gRPC 服务器
	grpcServer := grpc.NewServer()

	// 注册服务
	embeddingsService := &embeddingsServer{}
	embeddings.RegisterEmbeddingsServiceServer(grpcServer, embeddingsService)

	log.Printf("gRPC 服务启动，监听端口: %s", port)

	// 优雅关闭
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("收到关闭信号，正在关闭服务...")
		grpcServer.GracefulStop()
	}()

	// 启动服务器（阻塞）
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC 服务启动失败: %v", err)
	}
}

