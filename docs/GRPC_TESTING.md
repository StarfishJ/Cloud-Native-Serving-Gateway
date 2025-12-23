# gRPC 服务测试指南

## ✅ 实现完成总结

所有 gRPC 相关代码已实现并编译通过：

1. ✅ protobuf 定义文件 (`api/proto/embeddings.proto`)
2. ✅ 生成的 Go 代码 (`api/proto/embeddings/`)
3. ✅ gRPC 服务端 (`cmd/embeddings/main.go`)
4. ✅ gRPC 客户端封装 (`internal/embeddings/client.go`)
5. ✅ Worker 集成 (`cmd/worker/main.go`)
6. ✅ Docker 配置 (`Dockerfile.embeddings`, `docker-compose.yml`)

## 🚀 测试步骤

### 前置条件

1. **确保 Docker Desktop 正在运行**
2. **确保所有依赖已安装**

### 步骤 1: 启动所有服务

```powershell
# 构建并启动所有服务
docker-compose up -d --build

# 等待服务启动（约 10-15 秒）
Start-Sleep -Seconds 15

# 检查服务状态
docker-compose ps
```

应该看到以下服务都在运行：
- ✅ gateway
- ✅ postgres
- ✅ redis
- ✅ kafka
- ✅ embeddings (新增)
- ✅ worker

### 步骤 2: 验证服务启动

**检查 Embeddings 服务日志**：
```powershell
docker-compose logs embeddings
```

应该看到：
```
gRPC 服务启动，监听端口: 50051
```

**检查 Worker 日志**：
```powershell
docker-compose logs worker
```

应该看到：
```
Connected to embeddings service at embeddings:50051
Worker started, waiting for messages...
```

### 步骤 3: 发送测试请求

**发送索引请求**：
```powershell
$body = @{
    title = "测试文档 - gRPC 集成"
    content = "这是一个用于测试 gRPC 集成的文档。我们将验证 Worker 能够正确调用 Embeddings 服务生成向量。内容需要足够长以便分块处理。这段内容包含了足够的信息来测试文档分块和向量生成的功能。"
} | ConvertTo-Json

Invoke-WebRequest -Uri "http://localhost:8080/index" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body `
    -UseBasicParsing
```

**预期响应**：
```json
{
  "document_id": 1,
  "status": "QUEUED",
  "message": "Document queued for processing"
}
```

### 步骤 4: 观察处理流程

**查看 Worker 实时日志**：
```powershell
docker-compose logs -f worker
```

应该看到类似输出：
```
Processing message: event_id=xxx, document_id=1
Document 1: split into 2 chunks
Generated embedding for chunk 0: dimension=1536
Saved chunk 0 to database
Generated embedding for chunk 1: dimension=1536
Saved chunk 1 to database
Successfully processed: event_id=xxx, document_id=1
```

**查看 Embeddings 服务日志**：
```powershell
docker-compose logs -f embeddings
```

应该看到：
```
收到生成向量请求: text=这是一个用于测试...
生成向量成功: dimension=1536
```

### 步骤 5: 验证数据库

**检查 chunks 表**：
```powershell
docker-compose exec postgres psql -U postgres -d gateway_db -c "SELECT id, document_id, chunk_index, LEFT(content, 30) as content_preview, embedding IS NOT NULL as has_embedding FROM chunks ORDER BY id DESC LIMIT 5;"
```

应该看到：
- `has_embedding` 为 `t` (true)
- `embedding` 字段包含 JSON 格式的向量数组

**检查文档状态**：
```powershell
docker-compose exec postgres psql -U postgres -d gateway_db -c "SELECT id, title, status FROM documents ORDER BY id DESC LIMIT 5;"
```

应该看到文档状态为 `READY`。

## 🔍 故障排查

### 问题 1: Embeddings 服务无法启动

**检查日志**：
```powershell
docker-compose logs embeddings
```

**常见原因**：
- 端口 50051 被占用
- 编译错误

**解决方案**：
```powershell
# 检查端口占用
netstat -ano | findstr :50051

# 重新构建
docker-compose build embeddings
docker-compose up -d embeddings
```

### 问题 2: Worker 无法连接到 Embeddings 服务

**检查日志**：
```powershell
docker-compose logs worker | Select-String -Pattern "embedding|gRPC|connection"
```

**常见原因**：
- Embeddings 服务未启动
- 网络配置问题
- 地址配置错误

**解决方案**：
```powershell
# 检查服务是否在同一网络
docker network inspect cloud-nativeservinggateway_gateway-network

# 检查 Worker 环境变量
docker-compose exec worker env | Select-String EMBEDDINGS
```

### 问题 3: 向量未生成

**检查步骤**：
1. 确认 Embeddings 服务收到请求（查看日志）
2. 确认 Worker 调用了 gRPC 服务（查看日志）
3. 检查数据库是否有 embedding 数据

**调试命令**：
```powershell
# 查看完整的处理日志
docker-compose logs worker | Select-String -Pattern "chunk|embedding|vector"

# 手动测试 gRPC 服务（需要安装 grpcurl）
grpcurl -plaintext -d '{"text": "test"}' localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding
```

## 📊 性能测试

### 测试批量处理

```powershell
# 发送多个文档
1..10 | ForEach-Object {
    $body = @{
        title = "测试文档 $_"
        content = "这是第 $_ 个测试文档。内容足够长以便测试分块和向量生成功能。"
    } | ConvertTo-Json
    
    Invoke-WebRequest -Uri "http://localhost:8080/index" `
        -Method POST `
        -ContentType "application/json" `
        -Body $body `
        -UseBasicParsing | Out-Null
    
    Write-Host "已发送文档 $_"
    Start-Sleep -Milliseconds 500
}
```

### 监控资源使用

```powershell
# 查看容器资源使用
docker stats --no-stream
```

## ✅ 成功标准

测试成功的标志：

1. ✅ Embeddings 服务正常启动并监听端口 50051
2. ✅ Worker 成功连接到 Embeddings 服务
3. ✅ 发送索引请求后，Worker 能够处理消息
4. ✅ Worker 成功调用 gRPC 服务生成向量
5. ✅ 数据库中的 chunks 表包含 embedding 数据
6. ✅ 文档状态从 QUEUED → PROCESSING → READY

## 📝 测试脚本

使用提供的测试脚本：
```powershell
.\test_grpc.ps1
```

脚本会自动检查服务状态、发送请求并查看日志。

## 🎯 下一步

测试通过后，可以考虑：

1. **集成真实的嵌入模型**（OpenAI API、本地模型）
2. **添加缓存机制**（Redis 缓存常用向量）
3. **添加监控指标**（Prometheus 监控 gRPC 调用）
4. **性能优化**（批量处理、连接池）
5. **安全性**（TLS 加密、认证）

