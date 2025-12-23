# 测试指南

## 🚀 快速开始

### 1. 启动所有服务

```powershell
cd "D:\Cloud-Native Serving Gateway"
docker-compose up -d --build

# 等待服务启动（约 10-15 秒）
Start-Sleep -Seconds 15

# 检查所有服务状态
docker-compose ps
```

**预期输出**：所有服务状态都是 `Up`

---

## ✅ 功能测试

### 测试 1：健康检查

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing
```

**预期**：
- 状态码：200
- 返回 JSON：
  ```json
  {
    "status": "healthy",
    "service": "gateway",
    "database": "healthy",
    "redis": "healthy"
  }
  ```

---

### 测试 2：文档索引（异步处理）

```powershell
$body = @{
    title = "测试文档"
    content = "这是一段测试文档内容，用于验证异步处理流程。内容需要足够长，以便测试文档分块和向量生成功能。"
} | ConvertTo-Json

$response = Invoke-WebRequest -Uri "http://localhost:8080/index" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body `
    -UseBasicParsing

$response.Content | ConvertFrom-Json
```

**预期**：
- 状态码：200
- 返回 JSON：
  ```json
  {
    "id": 1,
    "status": "QUEUED",
    "message": "Document queued successfully"
  }
  ```

**验证异步处理**：
```powershell
# 查看 Worker 日志（新终端）
docker-compose logs -f worker
```

**预期日志**：
```
Processing message: event_id=..., document_id=1
Document 1: split into X chunks
Generated embedding for chunk 0: dimension=1536
Saved chunk 0 to database
...
Successfully processed: event_id=..., document_id=1
```

**验证数据库**：
```powershell
docker-compose exec postgres psql -U postgres -d gateway_db -c "SELECT id, status FROM documents ORDER BY id DESC LIMIT 5;"
```

**预期**：文档状态从 `QUEUED` → `PROCESSING` → `READY`

---

### 测试 3：文档搜索（带缓存）

```powershell
# 第一次搜索（缓存未命中）
Invoke-WebRequest -Uri "http://localhost:8080/search?query=测试&page=1&page_size=10" -UseBasicParsing

# 第二次搜索（缓存命中）
Invoke-WebRequest -Uri "http://localhost:8080/search?query=测试&page=1&page_size=10" -UseBasicParsing
```

**预期**：
- 第一次：返回文档列表
- 第二次：从 Redis 缓存返回，响应更快

**验证缓存指标**：
- 打开 Grafana：`http://localhost:3000`
- 查看 Dashboard，观察缓存命中率

---

### 测试 4：Rate Limiting（限流）

```powershell
# 快速发送多个请求
1..20 | ForEach-Object {
    Invoke-WebRequest -Uri "http://localhost:8080/index" `
        -Method POST `
        -ContentType "application/json" `
        -Body '{"title":"test","content":"test"}' `
        -UseBasicParsing | Select-Object StatusCode
}
```

**预期**：
- 前几个请求：状态码 200
- 后面的请求：状态码 429（Too Many Requests）
- 响应头包含：`X-RateLimit-Remaining`、`X-RateLimit-Reset`

---

### 测试 5：gRPC Embeddings 服务

```powershell
# 方法 1：使用测试程序
go run .\test_grpc_client.go
```

**预期输出**：
```
维度: 1536
向量长度: 1536
前 5 个值: [0.xx 0.xx ...]
```

```powershell
# 方法 2：使用 grpcurl（如果已安装）
$body = @{ text = "Hello world" } | ConvertTo-Json
grpcurl -plaintext -d "$body" localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding
```

---

## 📊 性能测试（k6）

### 基础压测

```powershell
k6 run .\k6_index_test.js
```

**观察指标**：
- `http_reqs` - 每秒请求数（QPS）
- `http_req_duration` - 延迟分布（P90、P95、P99）
- `checks{status is 200 or 429}` - 通过率

**预期结果**（50 VUs，1 分钟）：
- QPS：~450-500
- P95 延迟：< 10ms
- 通过率：100%（200 或 429 都算通过）

### 调整压测强度

修改 `k6_index_test.js`：

```js
export const options = {
  vus: 100,          // 增加到 100 并发
  duration: '2m',    // 延长到 2 分钟
  // ...
};
```

---

## 📈 监控验证

### Grafana Dashboard

1. **打开 Grafana**：`http://localhost:3000`
   - 账号：`admin`
   - 密码：`admin`

2. **查看 Dashboard**
   - 进入 "Gateway Dashboard"
   - 观察指标：
     - HTTP 请求 QPS
     - 请求延迟（P50、P95、P99）
     - 错误率
     - 缓存命中率

### Prometheus

1. **打开 Prometheus**：`http://localhost:9090`

2. **查询指标**
   ```
   http_requests_total
   http_request_duration_seconds
   cache_hits_total
   ```

---

## 🐛 故障排查

### 问题 1：服务无法启动

**检查日志**：
```powershell
docker-compose logs gateway
docker-compose logs worker
docker-compose logs embeddings
```

**常见原因**：
- 端口被占用
- 数据库/Redis/Kafka 未启动
- 环境变量配置错误

### 问题 2：Worker 无法处理消息

**检查 Kafka**：
```powershell
docker-compose logs kafka
```

**检查 Worker**：
```powershell
docker-compose logs worker | Select-String -Pattern "error|failed"
```

**常见原因**：
- Kafka 未启动
- Worker 无法连接 Embeddings 服务
- 数据库连接失败

### 问题 3：限流不生效

**检查 Redis**：
```powershell
docker-compose exec redis redis-cli -a redis KEYS "ratelimit:*"
```

**检查配置**：
- 确认 Rate Limiting 中间件已注册
- 检查 Redis 连接是否正常

---

## 📝 完整测试流程

### 端到端测试（推荐）

```powershell
# 1. 启动所有服务
docker-compose up -d --build
Start-Sleep -Seconds 15

# 2. 健康检查
Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing

# 3. 发送索引请求
$body = @{ title = "测试"; content = "测试内容..." } | ConvertTo-Json
Invoke-WebRequest -Uri "http://localhost:8080/index" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body `
    -UseBasicParsing

# 4. 等待处理（10 秒）
Start-Sleep -Seconds 10

# 5. 查看 Worker 日志
docker-compose logs --tail=20 worker

# 6. 验证数据库
docker-compose exec postgres psql -U postgres -d gateway_db -c "SELECT id, status FROM documents ORDER BY id DESC LIMIT 5;"

# 7. 搜索文档
Invoke-WebRequest -Uri "http://localhost:8080/search?query=测试" -UseBasicParsing

# 8. 查看 Grafana
# 浏览器打开：http://localhost:3000
```

---

## ✅ 成功标准

所有测试通过的标准：

1. ✅ 所有服务正常启动（`docker-compose ps` 显示 Up）
2. ✅ `/health` 返回 200，数据库和 Redis 都是 healthy
3. ✅ `/index` 返回 200，文档成功入队
4. ✅ Worker 日志显示成功处理消息
5. ✅ 数据库中文档状态变为 `READY`
6. ✅ `/search` 能返回文档列表
7. ✅ Grafana 显示监控指标
8. ✅ k6 压测显示系统稳定（QPS、延迟在预期范围内）

---

## 🎯 测试脚本

可以使用提供的测试脚本：

```powershell
# gRPC 集成测试
.\test_grpc.ps1

# 本地服务测试
.\test_grpc_local.ps1

# 启动本地服务
.\start_local_services.ps1
```

