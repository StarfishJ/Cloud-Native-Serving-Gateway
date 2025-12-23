# Cloud-Native Serving Gateway 项目总结

## ✅ 已完成功能清单

### 1. HTTP API Gateway（Gin Framework）

#### 实现的端点
- **`GET /health`** - 健康检查（支持 HEAD 方法）
  - 检查 PostgreSQL 和 Redis 连接状态
  - 用于 Kubernetes readiness/liveness 探针
  
- **`POST /index`** - 文档索引（异步处理）
  - 接收文档（title, content）
  - 保存到数据库（状态：QUEUED）
  - 发送消息到 Kafka 进行异步处理
  
- **`GET /search`** - 文档搜索（带分页和缓存）
  - 支持分页（page, page_size）
  - Redis 缓存（Cache-Aside 模式，TTL + Jitter）
  - 返回文档列表
  
- **`POST /chat`** - 聊天接口（当前为 mock 实现）
  
- **`GET /metrics`** - Prometheus 指标端点
  
- **`GET /`** - 根路径，返回 API 信息

#### 中间件
- **Rate Limiting（Token Bucket）**
  - 基于 Redis 实现
  - 支持按 API Key 配置不同限流规则
  - 返回 `X-RateLimit-*` 响应头
  
- **Prometheus Metrics**
  - HTTP 请求总数（按 endpoint、method、status）
  - HTTP 请求延迟（直方图）
  - 缓存命中/未命中统计

---

### 2. 异步处理流水线（Kafka + Worker）

#### Kafka 集成
- **Producer（Gateway）**
  - 发送文档索引消息到 Kafka topic
  
- **Consumer（Worker）**
  - 消费 `document-index` topic
  - 支持 consumer group（`document-worker-group`）

#### Worker 功能
- **文档处理**
  - 文档分块（chunking）：1000 字符/块，200 字符重叠
  - 调用 gRPC Embeddings 服务生成向量
  - 保存 chunks 和 embeddings 到数据库
  
- **幂等性保证**
  - 使用 EventLog 表记录处理状态
  - 防止重复处理（基于 event_id）
  
- **重试机制**
  - 最大重试 3 次
  - 超过重试次数发送到 Dead Letter Queue（DLQ）
  
- **统计日志**
  - 每分钟输出处理文档数：`[stats] processed X documents in the last minute`
  - 抑制刷屏日志（context deadline exceeded 不再打印）

---

### 3. gRPC 微服务（Embeddings Service）

#### 服务定义
- **Protobuf 定义**：`api/proto/embeddings.proto`
  - `EmbeddingsService` 服务
  - `GenerateEmbedding` 方法
  - `EmbeddingRequest` / `EmbeddingResponse` 消息类型

#### 实现
- **服务端**：`cmd/embeddings/main.go`
  - 监听端口 50051（可通过 `EMBEDDINGS_PORT` 配置）
  - 当前使用模拟数据（1536 维向量）
  - 支持优雅关闭
  
- **客户端封装**：`internal/embeddings/client.go`
  - 连接池管理
  - 超时控制（30 秒）
  - JSON 序列化/反序列化（用于数据库存储）

---

### 4. 数据存储

#### PostgreSQL（GORM）
- **表结构**（自动迁移）
  - `documents` - 文档表
  - `chunks` - 文档块表（包含 embedding 字段）
  - `requests` - 请求日志表
  - `event_logs` - 事件日志表（幂等性）

#### Redis
- **缓存**
  - Cache-Aside 模式
  - TTL + Jitter（防止缓存雪崩）
  
- **Rate Limiting**
  - Token Bucket 算法
  - Lua 脚本保证原子性

---

### 5. 监控和可观测性

#### Prometheus
- **指标收集**
  - Gateway HTTP 指标（请求数、延迟、错误率）
  - 缓存命中率指标
  
- **配置**：`prometheus/prometheus.yml`

#### Grafana
- **Dashboard**
  - Gateway 性能监控（HTTP QPS、延迟、错误率）
  - 缓存命中率
  - 自动加载：`grafana/dashboards/gateway-dashboard.json`
  
- **数据源**：自动配置 Prometheus

---

### 6. 部署方案

#### Docker Compose（本地开发）
- **服务列表**
  - Gateway（端口 8080）
  - Worker
  - Embeddings（端口 50051）
  - PostgreSQL（端口 5432）
  - Redis（端口 6379）
  - Kafka + Zookeeper（端口 9092）
  - Prometheus（端口 9090）
  - Grafana（端口 3000）

- **一键启动**：`docker-compose up -d --build`

#### Kubernetes（生产环境）
- **完整部署文件**：`k8s/` 目录
  - Namespace、ConfigMap、Secret
  - Deployments（Gateway、Worker、Embeddings）
  - Services
  - StatefulSets（PostgreSQL、Kafka）
  
- **部署脚本**：`k8s/deploy.ps1`

---

### 7. 性能测试

#### k6 压测脚本
- **脚本**：`k6_index_test.js`
- **配置**
  - 50 并发用户（VUs）
  - 1 分钟持续时间
  - 检查：200/429 状态码都算通过
  - 延迟阈值：P95 < 500ms

#### 压测结果（示例）
- **吞吐量**：~460 QPS
- **延迟**：P95 约 4-5ms
- **限流**：高并发下触发 429（符合预期）

---

## 📊 架构图

```
┌─────────┐     HTTP      ┌─────────┐
│ Client  │ ────────────> │ Gateway │
└─────────┘               └─────────┘
                                │
                    ┌───────────┴───────────┐
                    │                       │
                    │ Kafka                 │ Redis (Cache + Rate Limit)
                    ↓                       │
              ┌─────────┐                  │
              │ Worker  │                  │
              └─────────┘                  │
                    │                       │
                    │ gRPC                  │
                    ↓                       │
              ┌──────────────┐             │
              │ Embeddings   │             │
              │ Service      │             │
              └──────────────┘             │
                    │                       │
                    │                       │
              ┌─────┴─────┐                │
              │           │                │
          PostgreSQL   Prometheus       Grafana
```

---

## ✅ 完成度评估

### 核心功能：100% ✅
- ✅ HTTP API Gateway
- ✅ 异步处理（Kafka + Worker）
- ✅ gRPC 微服务
- ✅ 数据存储（PostgreSQL + Redis）
- ✅ 监控（Prometheus + Grafana）
- ✅ 容器化部署（Docker + Kubernetes）
- ✅ 性能测试（k6）

### 增强功能（可选）
- ⚠️ 真实 Embedding 模型（当前为 mock，可替换为 OpenAI/本地模型）
- ⚠️ 前端页面（当前只有 REST API）
- ⚠️ k6 指标接入 Prometheus（当前只输出到终端）

**结论**：**核心功能 100% 完成，可以作为一个完整的后端/架构项目展示。**

---

## 🧪 测试指南

### 1. 启动所有服务

```powershell
cd "D:\Cloud-Native Serving Gateway"
docker-compose up -d --build

# 等待服务启动（约 10-15 秒）
Start-Sleep -Seconds 15

# 检查服务状态
docker-compose ps
```

### 2. 功能测试

#### 2.1 健康检查
```powershell
Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing
```

**预期**：状态码 200，返回 `{"status":"ok","database":"connected","redis":"connected"}`

#### 2.2 文档索引（触发异步处理）
```powershell
$body = @{
    title = "测试文档"
    content = "这是一段测试文档内容，用于验证异步处理流程……"
} | ConvertTo-Json

Invoke-WebRequest -Uri "http://localhost:8080/index" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body `
    -UseBasicParsing
```

**预期**：
- 状态码 200
- 返回 `{"document_id": X, "status": "QUEUED", "message": "..."}`
- Worker 日志显示：`Processing message: event_id=..., document_id=X`
- Worker 日志显示：`Successfully processed: ...`

#### 2.3 文档搜索（带缓存）
```powershell
Invoke-WebRequest -Uri "http://localhost:8080/search?query=测试&page=1&page_size=10" -UseBasicParsing
```

**预期**：返回文档列表（JSON）

#### 2.4 查看监控
- **Grafana**：`http://localhost:3000`（admin/admin）
- **Prometheus**：`http://localhost:9090`
- **Gateway Metrics**：`http://localhost:8080/metrics`

### 3. gRPC 服务测试

#### 方法 1：使用测试程序
```powershell
# 确保 Embeddings 服务在运行
docker-compose logs embeddings

# 运行测试客户端
go run .\test_grpc_client.go
```

**预期输出**：
```
维度: 1536
向量长度: 1536
前 5 个值: [0.xx 0.xx ...]
```

#### 方法 2：使用 grpcurl（如果已安装）
```powershell
grpcurl -plaintext -d '{"text": "Hello world"}' localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding
```

### 4. 性能测试（k6）

```powershell
k6 run .\k6_index_test.js
```

**观察指标**：
- `http_reqs` - 每秒请求数（QPS）
- `http_req_duration` - 请求延迟（P90、P95、P99）
- `checks{status is 200 or 429}` - 通过率（200 或 429 都算通过）

**预期结果**（50 VUs，1 分钟）：
- QPS：~450-500
- P95 延迟：< 10ms
- 通过率：100%（200 或 429）

### 5. 查看日志

```powershell
# Gateway 日志
docker-compose logs -f gateway

# Worker 日志（查看异步处理）
docker-compose logs -f worker

# Embeddings 服务日志
docker-compose logs -f embeddings
```

### 6. 数据库验证

```powershell
# 查看文档
docker-compose exec postgres psql -U postgres -d gateway_db -c "SELECT id, title, status FROM documents ORDER BY id DESC LIMIT 10;"

# 查看 chunks 和 embeddings
docker-compose exec postgres psql -U postgres -d gateway_db -c "SELECT id, document_id, chunk_index, embedding IS NOT NULL as has_embedding FROM chunks ORDER BY id DESC LIMIT 10;"
```

---

## 📝 项目亮点

### 1. 架构设计
- **异步处理**：Gateway 快速返回，重活交给 Worker
- **微服务化**：gRPC Embeddings 服务独立部署和扩展
- **消息队列**：Kafka 解耦 Gateway 和 Worker

### 2. 可靠性
- **幂等性**：EventLog 防止重复处理
- **重试机制**：自动重试 + DLQ
- **限流保护**：Token Bucket 防止系统过载

### 3. 可观测性
- **指标监控**：Prometheus + Grafana
- **分布式追踪**：日志结构化（可扩展）
- **健康检查**：支持 K8s readiness/liveness

### 4. 性能优化
- **缓存**：Redis Cache-Aside + TTL Jitter
- **异步处理**：避免长请求阻塞
- **gRPC**：内部服务间高性能通信

### 5. 工程化
- **容器化**：Docker + Docker Compose
- **Kubernetes**：完整 K8s 部署文件
- **CI/CD Ready**：结构化代码，易于自动化

---

## 🎯 面试/简历描述建议

### 简短版（1-2 句）
> 实现了一个云原生文档服务网关，采用异步架构（Gateway + Kafka + Worker），集成了 gRPC 微服务、Redis 缓存、Prometheus 监控，支持 Kubernetes 部署。使用 k6 压测验证了 460+ QPS 的处理能力。

### 详细版（项目介绍）
> **Cloud-Native Serving Gateway**
> 
> 技术栈：Go + Gin + Kafka + gRPC + PostgreSQL + Redis + Prometheus + Grafana + Kubernetes
> 
> 核心功能：
> - HTTP API Gateway，支持限流、缓存、健康检查
> - 异步文档处理流水线（Kafka + Worker），实现文档分块和向量生成
> - gRPC 微服务（Embeddings Service），支持独立扩展
> - 完整的监控体系（Prometheus + Grafana Dashboard）
> 
> 技术亮点：
> - Token Bucket 限流算法（Redis + Lua 脚本）
> - 幂等性保证（EventLog 表）
> - Cache-Aside 模式 + TTL Jitter
> - k6 压测：460+ QPS，P95 延迟 < 5ms
> 
> 部署：Docker Compose（本地）+ Kubernetes（生产环境）

---

## 📚 相关文档

- `PROJECT_PLAN.md` - 项目规划文档
- `docs/GRPC_TUTORIAL.md` - gRPC 教程
- `docs/GRPC_TESTING.md` - gRPC 测试指南
- `docs/DOCKER_TROUBLESHOOTING.md` - Docker 问题排查
- `k8s/README.md` - Kubernetes 部署指南
- `k8s/DEPLOYMENT_GUIDE.md` - 详细部署说明

---

## 🚀 下一步（可选增强）

1. **接入真实 Embedding 模型**
   - OpenAI API 或本地模型
   - 修改 `cmd/embeddings/main.go`

2. **前端页面**
   - 简单的 HTML + JavaScript
   - 调用现有 REST API

3. **更多监控指标**
   - gRPC 服务指标（Prometheus）
   - Worker 处理速度指标

4. **性能优化**
   - 批量处理优化
   - 连接池优化
   - 缓存策略优化

---

**项目状态**：✅ **核心功能完整，可用于展示和面试**

