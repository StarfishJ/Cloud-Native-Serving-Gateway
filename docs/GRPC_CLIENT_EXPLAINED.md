# gRPC 客户端集成说明

## 第四步完成：在 Worker 中调用 gRPC 客户端

### 修改的文件

1. **`internal/config/config.go`** - 添加 Embeddings 配置
2. **`internal/models/chunk.go`** - 添加 Embedding 字段
3. **`internal/embeddings/client.go`** - 新建 gRPC 客户端封装
4. **`cmd/worker/main.go`** - 集成 gRPC 客户端调用

### 核心实现

#### 1. gRPC 客户端封装 (`internal/embeddings/client.go`)

```go
type Client struct {
    client embeddings.EmbeddingsServiceClient
    conn   *grpc.ClientConn
}
```

**功能**：
- 连接到 gRPC 服务
- 提供 `GenerateEmbedding` 方法调用服务
- 自动处理连接管理

#### 2. Worker 集成

**初始化客户端**：
```go
embeddingsClient, err = embeddings.NewClient(cfg.Embeddings.Address)
defer embeddingsClient.Close()
```

**调用 gRPC 服务**：
```go
embedding, dimension, err := embeddingsClient.GenerateEmbedding(ctx, chunkText)
```

#### 3. 文档处理流程

1. **分块（Chunking）**：
   - 将文档分割成多个 chunks
   - 每个 chunk 最大 1000 字符
   - chunks 之间重叠 200 字符（保持上下文）

2. **生成向量（Embedding）**：
   - 为每个 chunk 调用 gRPC 服务
   - 设置 30 秒超时（避免卡住）
   - 将向量转换为 JSON 存储到数据库

3. **保存到数据库**：
   - 保存 chunk 内容和向量

### 配置说明

环境变量：
- `EMBEDDINGS_ADDRESS` - gRPC 服务地址（默认：`localhost:50051`）

在 Docker/Kubernetes 中：
- `EMBEDDINGS_ADDRESS=embeddings-service:50051`

### 数据库变更

Chunk 模型新增字段：
```go
Embedding string `gorm:"type:jsonb"` // 存储为 JSON 数组
```

需要运行数据库迁移：
```sql
ALTER TABLE chunks ADD COLUMN embedding jsonb;
```

### 测试流程

1. 启动 Embeddings 服务：
   ```bash
   go run cmd/embeddings/main.go
   ```

2. 启动 Worker：
   ```bash
   EMBEDDINGS_ADDRESS=localhost:50051 go run cmd/worker/main.go
   ```

3. 发送索引请求：
   ```bash
   # 通过 Gateway API
   curl -X POST http://localhost:8080/index \
     -H "Content-Type: application/json" \
     -d '{"title": "Test", "content": "This is a test document..."}'
   ```

### 下一步

- ✅ gRPC 客户端已集成
- ⏳ 添加到 Docker Compose（第五步）

