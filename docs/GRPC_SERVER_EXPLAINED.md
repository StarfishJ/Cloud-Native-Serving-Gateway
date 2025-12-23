# gRPC 服务端实现说明

## 第三步完成：gRPC 服务端实现

### 文件位置

`cmd/embeddings/main.go` - Embeddings 服务的主入口

### 核心实现

#### 1. 服务结构体

```go
type embeddingsServer struct {
    embeddings.UnimplementedEmbeddingsServiceServer
}
```

**说明**：
- 嵌入 `UnimplementedEmbeddingsServiceServer` 以保持向前兼容
- 如果将来添加新方法但没有实现，会返回 "not implemented" 而不是 panic

#### 2. 实现接口方法

```go
func (s *embeddingsServer) GenerateEmbedding(ctx context.Context, req *embeddings.EmbeddingRequest) (*embeddings.EmbeddingResponse, error)
```

**功能**：
- 接收文本输入（`req.Text`）
- 生成嵌入向量（当前使用模拟数据）
- 返回向量和维度

**当前实现**：
- 生成 1536 维的模拟向量（类似 OpenAI embedding）
- 基于文本长度生成不同的值

#### 3. 启动服务器

```go
lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
grpcServer := grpc.NewServer()
embeddings.RegisterEmbeddingsServiceServer(grpcServer, embeddingsService)
grpcServer.Serve(lis)
```

**步骤**：
1. 创建 TCP 监听器（默认端口 50051）
2. 创建 gRPC 服务器
3. 注册服务
4. 启动服务器（阻塞）

### 如何测试

#### 方法 1：使用 grpcurl（推荐）

```bash
# 安装 grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# 启动服务
go run cmd/embeddings/main.go

# 在另一个终端调用
grpcurl -plaintext -d '{"text": "Hello world"}' localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding
```

#### 方法 2：使用 Go 客户端

```go
conn, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
client := embeddings.NewEmbeddingsServiceClient(conn)
resp, _ := client.GenerateEmbedding(ctx, &embeddings.EmbeddingRequest{
    Text: "Hello world",
})
```

### 下一步

1. ✅ 服务端已实现
2. 🔄 在 Worker 中调用 gRPC 客户端（第四步）
3. ⏳ 添加到 Docker Compose（第五步）

### 后续改进建议

- [ ] 集成真实的嵌入模型（OpenAI API、本地模型）
- [ ] 添加缓存机制（Redis）
- [ ] 添加 Prometheus 指标
- [ ] 支持批量处理
- [ ] 添加超时控制
- [ ] 添加日志和追踪

