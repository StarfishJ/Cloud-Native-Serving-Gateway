# 项目文件架构

## 📁 目录结构总览

```
Cloud-Native Serving Gateway/
├── cmd/                          # 应用程序入口点
│   ├── gateway/                  # Gateway 服务
│   │   └── main.go
│   ├── worker/                   # Worker 服务（Kafka Consumer）
│   │   └── main.go
│   └── embeddings/               # Embeddings gRPC 服务
│       ├── main.go
│       └── README.md
│
├── internal/                      # 内部包（不对外暴露）
│   ├── config/                   # 配置管理
│   │   └── config.go
│   ├── database/                 # 数据库连接和迁移
│   │   └── database.go
│   ├── handler/                  # HTTP 处理器
│   │   ├── handler.go           # 路由注册
│   │   ├── health.go            # 健康检查
│   │   ├── index.go             # 文档索引
│   │   ├── search.go            # 文档搜索
│   │   ├── chat.go              # 聊天接口
│   │   └── root.go              # 根路径
│   ├── middleware/               # 中间件
│   │   ├── metrics.go           # Prometheus 指标中间件
│   │   └── ratelimit.go         # 限流中间件
│   ├── models/                   # 数据模型（GORM）
│   │   ├── document.go          # 文档模型
│   │   ├── chunk.go             # 文档块模型
│   │   ├── event_log.go         # 事件日志模型（幂等性）
│   │   └── request.go           # 请求日志模型
│   ├── redis/                    # Redis 客户端
│   │   └── redis.go
│   ├── ratelimit/                # 限流算法实现
│   │   └── rate_limiter.go      # Token Bucket 算法
│   ├── kafka/                    # Kafka 客户端
│   │   └── producer.go         # Kafka Producer
│   ├── metrics/                  # Prometheus 指标定义
│   │   └── metrics.go
│   └── embeddings/               # gRPC Embeddings 客户端封装
│       └── client.go
│
├── api/                          # API 定义（对外接口）
│   └── proto/                    # Protocol Buffers 定义
│       ├── embeddings.proto      # Embeddings 服务定义
│       ├── embeddings/           # 生成的 Go 代码
│       │   ├── embeddings.pb.go
│       │   └── embeddings_grpc.pb.go
│       ├── README.md
│       └── GENERATE_CODE.md
│
├── k8s/                          # Kubernetes 部署文件
│   ├── namespace.yaml            # 命名空间
│   ├── configmap.yaml            # 配置映射
│   ├── secret.yaml               # 密钥
│   ├── gateway-deployment.yaml  # Gateway 部署
│   ├── gateway-service.yaml     # Gateway 服务
│   ├── worker-deployment.yaml    # Worker 部署
│   ├── postgres-deployment.yaml # PostgreSQL 部署
│   ├── postgres-service.yaml    # PostgreSQL 服务
│   ├── redis-deployment.yaml     # Redis 部署
│   ├── redis-service.yaml        # Redis 服务
│   ├── kafka-deployment.yaml    # Kafka 部署
│   ├── kafka-service.yaml       # Kafka 服务
│   ├── deploy.ps1               # 部署脚本
│   ├── install-kind.ps1         # kind 安装脚本
│   ├── README.md
│   ├── DEPLOYMENT_GUIDE.md
│   └── DEPLOYMENT_SUCCESS.md
│
├── prometheus/                   # Prometheus 配置
│   └── prometheus.yml            # Prometheus 抓取配置
│
├── grafana/                      # Grafana 配置
│   ├── dashboards/               # Dashboard 定义
│   │   └── gateway-dashboard.json
│   └── provisioning/             # 自动配置
│       ├── datasources/          # 数据源配置
│       │   └── prometheus.yml
│       └── dashboards/            # Dashboard 配置
│           └── default.yml
│
├── docs/                         # 项目文档
│   ├── PROJECT_PLAN.md           # 项目规划
│   ├── GRPC_TUTORIAL.md          # gRPC 教程
│   ├── GRPC_TESTING.md           # gRPC 测试指南
│   ├── DOCKER_TROUBLESHOOTING.md # Docker 问题排查
│   ├── LOCAL_TESTING.md          # 本地测试指南
│   └── ...                       # 其他文档
│
├── scripts/                      # 工具脚本
│   ├── generate_proto.ps1        # Protobuf 代码生成脚本
│   ├── generate_protobuf_docker.ps1
│   └── generate_protobuf_simple.ps1
│
├── Dockerfile                    # Gateway 服务 Dockerfile
├── Dockerfile.worker             # Worker 服务 Dockerfile
├── Dockerfile.embeddings         # Embeddings 服务 Dockerfile
├── docker-compose.yml            # Docker Compose 配置
│
├── go.mod                        # Go 模块定义
├── go.sum                        # Go 依赖校验和
│
├── k6_index_test.js              # k6 压测脚本
│
├── test_grpc_client.go           # gRPC 客户端测试程序
├── test_grpc.ps1                 # gRPC 测试脚本
├── test_grpc_local.ps1           # 本地 gRPC 测试脚本
├── test_kafka.ps1                # Kafka 测试脚本
├── test_ratelimit.ps1            # 限流测试脚本
├── test.ps1                      # 通用测试脚本
├── start_local_services.ps1      # 本地服务启动脚本
│
├── PROJECT_SUMMARY.md            # 项目总结
├── TESTING_GUIDE.md              # 测试指南
├── RESUME_PROJECT_DESCRIPTION.md # 简历项目描述
├── PROJECT_STRUCTURE.md          # 本文件
├── README_GRPC.md                # gRPC README
├── README_TEST.md                # 测试 README
└── README_TEST_RATELIMIT.md      # 限流测试 README
```

---

## 📂 详细说明

### 1. `cmd/` - 应用程序入口点

**作用**：每个可执行程序的 `main` 函数入口

| 目录 | 说明 | 主要文件 |
|------|------|---------|
| `cmd/gateway/` | HTTP API Gateway 服务 | `main.go` - 启动 Gin 服务器，注册路由和中间件 |
| `cmd/worker/` | Kafka Consumer Worker | `main.go` - 消费 Kafka 消息，处理文档，调用 gRPC |
| `cmd/embeddings/` | gRPC Embeddings 服务 | `main.go` - 启动 gRPC 服务器，实现 EmbeddingsService |

**设计原则**：
- 每个服务有独立的 `main.go`
- 便于独立构建和部署
- 符合 Go 项目标准布局

---

### 2. `internal/` - 内部包（不对外暴露）

**作用**：项目内部实现，不对外提供 API

#### `internal/config/`
- **`config.go`**：配置管理
  - 从环境变量加载配置
  - 数据库、Redis、Kafka、gRPC 服务地址等

#### `internal/database/`
- **`database.go`**：数据库连接和迁移
  - GORM 初始化
  - 自动迁移表结构
  - 连接池管理

#### `internal/handler/`
- **`handler.go`**：路由注册中心
- **`health.go`**：`GET /health` - 健康检查
- **`index.go`**：`POST /index` - 文档索引（异步）
- **`search.go`**：`GET /search` - 文档搜索（带缓存）
- **`chat.go`**：`POST /chat` - 聊天接口（mock）
- **`root.go`**：`GET /` - API 信息

#### `internal/middleware/`
- **`metrics.go`**：Prometheus 指标中间件
  - HTTP 请求计数
  - 请求延迟直方图
- **`ratelimit.go`**：限流中间件
  - 基于 Token Bucket 算法
  - 设置 `X-RateLimit-*` 响应头

#### `internal/models/`
- **`document.go`**：文档模型（GORM）
- **`chunk.go`**：文档块模型（包含 embedding 字段）
- **`event_log.go`**：事件日志模型（幂等性保证）
- **`request.go`**：请求日志模型

#### `internal/redis/`
- **`redis.go`**：Redis 客户端封装
  - 连接管理
  - 缓存操作（Get/Set/Delete）
  - Ping 检查

#### `internal/ratelimit/`
- **`rate_limiter.go`**：Token Bucket 限流算法
  - Redis Lua 脚本实现
  - 支持按 API Key 配置

#### `internal/kafka/`
- **`producer.go`**：Kafka Producer
  - 发送文档索引消息
  - 消息序列化

#### `internal/metrics/`
- **`metrics.go`**：Prometheus 指标定义
  - HTTP 请求指标
  - 缓存命中率指标

#### `internal/embeddings/`
- **`client.go`**：gRPC Embeddings 客户端封装
  - 连接管理
  - 超时控制
  - JSON 序列化（用于数据库存储）

---

### 3. `api/` - API 定义（对外接口）

**作用**：定义对外提供的 API 接口

#### `api/proto/`
- **`embeddings.proto`**：Protocol Buffers 定义
  - `EmbeddingsService` 服务定义
  - `GenerateEmbedding` 方法
  - 请求/响应消息类型

#### `api/proto/embeddings/`
- **`embeddings.pb.go`**：生成的 Go 消息类型
- **`embeddings_grpc.pb.go`**：生成的 gRPC 服务接口

**生成方式**：使用 `protoc` 编译器从 `.proto` 文件生成

---

### 4. `k8s/` - Kubernetes 部署文件

**作用**：Kubernetes 生产环境部署配置

| 文件 | 说明 |
|------|------|
| `namespace.yaml` | 命名空间定义 |
| `configmap.yaml` | 配置映射（环境变量） |
| `secret.yaml` | 密钥（数据库密码等） |
| `*-deployment.yaml` | 各服务的 Deployment |
| `*-service.yaml` | 各服务的 Service |
| `deploy.ps1` | 一键部署脚本 |
| `install-kind.ps1` | kind 集群安装脚本 |

**服务列表**：
- Gateway
- Worker
- Embeddings
- PostgreSQL
- Redis
- Kafka + Zookeeper

---

### 5. `prometheus/` - Prometheus 配置

**作用**：Prometheus 监控配置

- **`prometheus.yml`**：Prometheus 抓取配置
  - 配置抓取 Gateway 的 `/metrics` 端点
  - 抓取间隔、超时等

---

### 6. `grafana/` - Grafana 配置

**作用**：Grafana 可视化配置

#### `grafana/dashboards/`
- **`gateway-dashboard.json`**：Gateway 监控 Dashboard
  - HTTP QPS
  - 请求延迟
  - 错误率
  - 缓存命中率

#### `grafana/provisioning/`
- **`datasources/prometheus.yml`**：自动配置 Prometheus 数据源
- **`dashboards/default.yml`**：自动加载 Dashboard

---

### 7. `docs/` - 项目文档

**作用**：项目相关文档

| 文件 | 说明 |
|------|------|
| `PROJECT_PLAN.md` | 项目规划文档 |
| `GRPC_TUTORIAL.md` | gRPC 教程 |
| `GRPC_TESTING.md` | gRPC 测试指南 |
| `DOCKER_TROUBLESHOOTING.md` | Docker 问题排查 |
| `LOCAL_TESTING.md` | 本地测试指南 |
| ... | 其他技术文档 |

---

### 8. `scripts/` - 工具脚本

**作用**：自动化工具脚本

- **`generate_proto.ps1`**：Protobuf 代码生成脚本
  - 自动运行 `protoc`
  - 清理和移动生成的文件

---

### 9. 根目录文件

#### Docker 相关
- **`Dockerfile`**：Gateway 服务镜像构建
- **`Dockerfile.worker`**：Worker 服务镜像构建
- **`Dockerfile.embeddings`**：Embeddings 服务镜像构建
- **`docker-compose.yml`**：本地开发环境编排

#### Go 相关
- **`go.mod`**：Go 模块定义和依赖
- **`go.sum`**：依赖校验和

#### 测试相关
- **`k6_index_test.js`**：k6 压测脚本
- **`test_grpc_client.go`**：gRPC 客户端测试程序
- **`test_*.ps1`**：各种测试脚本

#### 文档相关
- **`PROJECT_SUMMARY.md`**：项目总结
- **`TESTING_GUIDE.md`**：测试指南
- **`RESUME_PROJECT_DESCRIPTION.md`**：简历项目描述
- **`PROJECT_STRUCTURE.md`**：本文件

---

## 🏗️ 架构层次

```
┌─────────────────────────────────────────────────────────┐
│                    客户端层                                │
│              (HTTP Client / k6 / Postman)                 │
└────────────────────┬──────────────────────────────────────┘
                     │ HTTP
┌────────────────────▼──────────────────────────────────────┐
│                  Gateway 层                                │
│  cmd/gateway/main.go                                       │
│  ├── internal/handler/     (HTTP 处理器)                   │
│  ├── internal/middleware/  (限流、指标)                   │
│  └── internal/kafka/       (消息发送)                     │
└────────────────────┬──────────────────────────────────────┘
                     │ Kafka
┌────────────────────▼──────────────────────────────────────┐
│                  Worker 层                                 │
│  cmd/worker/main.go                                       │
│  ├── internal/database/    (数据存储)                     │
│  └── internal/embeddings/   (gRPC 客户端)                 │
└────────────────────┬──────────────────────────────────────┘
                     │ gRPC
┌────────────────────▼──────────────────────────────────────┐
│              Embeddings 服务层                              │
│  cmd/embeddings/main.go                                   │
│  └── api/proto/embeddings/  (gRPC 服务实现)              │
└───────────────────────────────────────────────────────────┘
```

---

## 📦 依赖关系

### 服务依赖
```
Gateway
  ├── PostgreSQL (数据库)
  ├── Redis (缓存 + 限流)
  └── Kafka (消息队列)

Worker
  ├── PostgreSQL (数据库)
  ├── Kafka (消息消费)
  └── Embeddings Service (gRPC)

Embeddings Service
  └── (独立服务，无外部依赖)
```

### 代码依赖
```
cmd/gateway/main.go
  ├── internal/config
  ├── internal/database
  ├── internal/redis
  ├── internal/handler
  ├── internal/middleware
  ├── internal/kafka
  └── internal/metrics

cmd/worker/main.go
  ├── internal/config
  ├── internal/database
  ├── internal/embeddings
  └── internal/models

cmd/embeddings/main.go
  └── api/proto/embeddings
```

---

## 🔧 构建和部署

### 本地开发
```powershell
# 启动所有服务
docker-compose up -d --build

# 运行测试
.\test_grpc.ps1
.\test_kafka.ps1
k6 run .\k6_index_test.js
```

### 生产部署
```powershell
# Kubernetes 部署
cd k8s
.\deploy.ps1
```

---

## 📝 文件命名规范

### Go 文件
- 包名与目录名一致
- 文件名使用小写字母和下划线
- `main.go` 用于程序入口

### 配置文件
- YAML 文件：`*.yaml` 或 `*.yml`
- JSON 文件：`*.json`
- 脚本文件：`*.ps1` (PowerShell)

### 文档文件
- Markdown：`*.md`
- 使用大写字母和下划线：`PROJECT_SUMMARY.md`

---

## 🎯 关键文件快速索引

| 功能 | 文件路径 |
|------|---------|
| Gateway 入口 | `cmd/gateway/main.go` |
| Worker 入口 | `cmd/worker/main.go` |
| Embeddings 入口 | `cmd/embeddings/main.go` |
| 路由注册 | `internal/handler/handler.go` |
| 限流实现 | `internal/ratelimit/rate_limiter.go` |
| 数据库模型 | `internal/models/` |
| gRPC 定义 | `api/proto/embeddings.proto` |
| Docker 编排 | `docker-compose.yml` |
| K8s 部署 | `k8s/*.yaml` |
| 压测脚本 | `k6_index_test.js` |

---

## 📚 相关文档

- `PROJECT_SUMMARY.md` - 项目功能总结
- `TESTING_GUIDE.md` - 测试指南
- `RESUME_PROJECT_DESCRIPTION.md` - 简历项目描述

