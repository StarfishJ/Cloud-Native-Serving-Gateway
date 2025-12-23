package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "cloud-native-serving-gateway/api/proto/embeddings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 1. 连接到本地 gRPC 服务
	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(5*time.Second),
	)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	client := pb.NewEmbeddingsServiceClient(conn)

	// 2. 发送请求
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := client.GenerateEmbedding(ctx, &pb.EmbeddingRequest{
		Text: "Hello world",
	})
	if err != nil {
		log.Fatalf("调用失败: %v", err)
	}

	// 3. 打印结果
	fmt.Printf("维度: %d\n", resp.Dimension)
	fmt.Printf("向量长度: %d\n", len(resp.Embedding))
	if len(resp.Embedding) > 5 {
		fmt.Printf("前 5 个值: %v\n", resp.Embedding[:5])
	} else {
		fmt.Printf("全部值: %v\n", resp.Embedding)
	}
}