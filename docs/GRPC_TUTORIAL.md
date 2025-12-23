# gRPC 服务实现教程

## 📚 什么是 gRPC？

**gRPC** = **g** (Google) + **RPC** (Remote Procedure Call，远程过程调用)

### 简单理解

想象你在调用一个函数，但这个函数在另一个服务上：

```go
// 本地函数调用
result := generateEmbedding("Hello world")

// gRPC 远程调用（看起来一样，但实际在另一个服务）
result := client.GenerateEmbedding("Hello world")
```

## 🏗️ 架构

```
┌─────────┐         gRPC          ┌──────────────┐
│ Worker  │ ───────────────────>  │ Embeddings   │
│(客户端)  │   (HTTP/2 + Protobuf) │ Service      │
│         │ <───────────────────   │ (服务端)      │
└─────────┘     返回向量           └──────────────┘
```

## 📝 实现步骤

### 步骤 1: 定义接口（protobuf）

就像定义函数签名一样，定义服务接口：

```protobuf
service EmbeddingsService {
  rpc GenerateEmbedding(EmbeddingRequest) returns (EmbeddingResponse);
}
```

### 步骤 2: 生成代码

protoc 编译器会根据 `.proto` 文件生成 Go 代码：
- 客户端代码（用于调用）
- 服务端接口（需要实现）

### 步骤 3: 实现服务端

实现 `EmbeddingsService` 接口：

```go
type server struct {
    // 实现接口
}

func (s *server) GenerateEmbedding(ctx context.Context, req *embeddings.EmbeddingRequest) (*embeddings.EmbeddingResponse, error) {
    // 生成向量的逻辑
    return &embeddings.EmbeddingResponse{
        Embedding: []float32{0.1, 0.2, ...},
        Dimension: 1536,
    }, nil
}
```

### 步骤 4: 启动服务

启动 gRPC 服务器，监听端口：

```go
lis, _ := net.Listen("tcp", ":50051")
grpcServer := grpc.NewServer()
embeddings.RegisterEmbeddingsServiceServer(grpcServer, &server{})
grpcServer.Serve(lis)
```

### 步骤 5: 客户端调用

在 Worker 中调用服务：

```go
conn, _ := grpc.Dial("embeddings-service:50051", grpc.WithInsecure())
client := embeddings.NewEmbeddingsServiceClient(conn)
resp, _ := client.GenerateEmbedding(ctx, &embeddings.EmbeddingRequest{
    Text: "Hello world",
})
```

## 🎯 为什么用 gRPC？

1. **性能好**：二进制格式，比 JSON 快 3-10 倍
2. **类型安全**：protobuf 定义，编译时检查
3. **流式传输**：支持双向流（后续可以扩展）
4. **适合微服务**：内部服务间通信的标准选择

## 📖 学习资源

- [gRPC 官方文档](https://grpc.io/docs/)
- [Protocol Buffers 指南](https://protobuf.dev/getting-started/gotutorial/)

