# gRPC 服务实现完成

## ✅ 所有步骤已完成

### 第一步：创建 protobuf 定义文件 ✅
- 文件：`api/proto/embeddings.proto`
- 定义了 `EmbeddingsService` 服务和消息类型

### 第二步：生成 Go 代码 ✅
- 生成了 `api/proto/embeddings/embeddings.pb.go`
- 生成了 `api/proto/embeddings/embeddings_grpc.pb.go`
- 使用脚本：`scripts/generate_proto.ps1`

### 第三步：实现 gRPC 服务端 ✅
- 文件：`cmd/embeddings/main.go`
- 实现了 `GenerateEmbedding` 方法
- 监听端口：50051

### 第四步：在 Worker 中调用 gRPC 客户端 ✅
- 创建了 `internal/embeddings/client.go` 客户端封装
- 在 Worker 中集成 gRPC 调用
- 实现了文档分块和向量生成流程

### 第五步：添加到 Docker Compose ✅
- 创建了 `Dockerfile.embeddings`
- 在 `docker-compose.yml` 中添加了 embeddings 服务
- 更新了 Worker 配置以连接到 embeddings 服务

## 📁 文件结构

```
.
├── api/proto/
│   ├── embeddings.proto                    # protobuf 定义
│   └── embeddings/
│       ├── embeddings.pb.go               # 生成的消息类型
│       └── embeddings_grpc.pb.go          # 生成的服务接口
├── cmd/
│   └── embeddings/
│       ├── main.go                        # gRPC 服务端实现
│       └── README.md
├── internal/
│   ├── embeddings/
│   │   └── client.go                      # gRPC 客户端封装
│   ├── config/
│   │   └── config.go                      # 添加了 EmbeddingsConfig
│   └── models/
│       └── chunk.go                       # 添加了 Embedding 字段
├── cmd/worker/
│   └── main.go                            # 集成了 gRPC 客户端调用
├── Dockerfile.embeddings                  # Embeddings 服务 Dockerfile
├── docker-compose.yml                     # 添加了 embeddings 服务
└── scripts/
    └── generate_proto.ps1                 # 代码生成脚本
```

## 🚀 使用方法

### 1. 启动所有服务

```bash
docker-compose up -d
```

### 2. 验证服务

**检查服务状态**：
```bash
docker-compose ps
```

**查看日志**：
```bash
docker-compose logs embeddings
docker-compose logs worker
```

### 3. 测试流程

1. **发送索引请求**：
   ```bash
   curl -X POST http://localhost:8080/index \
     -H "Content-Type: application/json" \
     -d '{
       "title": "测试文档",
       "content": "这是一段很长的测试文档内容..."
     }'
   ```

2. **查看处理结果**：
   ```bash
   # 查看 Worker 日志，确认调用了 gRPC 服务
   docker-compose logs -f worker
   ```

3. **检查数据库**：
   ```sql
   -- 查看 chunks 表，确认 embedding 字段已填充
   SELECT id, chunk_index, LEFT(content, 50), embedding IS NOT NULL as has_embedding
   FROM chunks
   ORDER BY id DESC
   LIMIT 10;
   ```

## 🔧 配置说明

### 环境变量

**Embeddings 服务**：
- `EMBEDDINGS_PORT` - 监听端口（默认：50051）

**Worker**：
- `EMBEDDINGS_ADDRESS` - gRPC 服务地址（默认：`localhost:50051`，Docker 中：`embeddings:50051`）

### 数据库迁移

Chunk 表新增 `embedding` 字段，需要运行迁移：

```sql
ALTER TABLE chunks ADD COLUMN IF NOT EXISTS embedding jsonb;
```

或者在应用启动时，GORM 会自动迁移（如果启用了 AutoMigrate）。

## 📊 流程说明

```
1. Gateway 接收索引请求
   ↓
2. 保存文档到数据库（状态：QUEUED）
   ↓
3. 发送消息到 Kafka
   ↓
4. Worker 消费消息
   ↓
5. Worker 分块文档内容
   ↓
6. Worker 调用 Embeddings gRPC 服务生成向量
   ↓
7. Worker 保存 chunks 和向量到数据库
   ↓
8. 更新文档状态为 READY
```

## 🎯 下一步改进建议

- [ ] 集成真实的嵌入模型（OpenAI API、本地模型）
- [ ] 添加缓存机制（Redis）缓存常用向量
- [ ] 添加 Prometheus 指标监控 gRPC 调用
- [ ] 支持批量生成向量
- [ ] 添加超时和重试机制
- [ ] 使用 TLS 加密 gRPC 连接（生产环境）
- [ ] 实现健康检查端点（gRPC Health Checking Protocol）

## 📚 学习资源

- [gRPC 官方文档](https://grpc.io/docs/)
- [Protocol Buffers 指南](https://protobuf.dev/)
- [gRPC Go 教程](https://grpc.io/docs/languages/go/)

