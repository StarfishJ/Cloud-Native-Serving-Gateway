# Cloud-Native Serving Gateway（云原生服务网关）项目计划

## 📋 项目概述

这是一个用于学习和面试准备的云原生（Cloud-Native）网关（Gateway）项目，通过实际构建一个完整的服务网关系统来掌握相关技术栈（Technology Stack）。

---

## 🏗️ 整体架构

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ HTTP/REST
       ▼
┌─────────────────────────────────┐
│   Gateway (Go)                  │
│  - HTTP Server                  │
│  - Rate Limiting (Redis)        │
│  - Cache (Redis)                │
│  - Metrics (Prometheus)         │
│  - Tracing (OpenTelemetry)      │
└──────┬──────────────┬───────────┘
       │              │
       │              │ gRPC (可选)
       │              ▼
       │        ┌──────────────┐
       │        │ Embed Service│
       │        │  (Mock/Real) │
       │        └──────────────┘
       │
       ▼              ▼
┌─────────────┐  ┌──────────┐
│  Postgres   │  │  Redis   │
│  - documents│  │  - Cache │
│  - chunks   │  │  - Rate  │
│  - requests │  │    Limit │
└──────┬──────┘  └──────────┘
       │
       │ (Kafka消息触发)
       ▼
┌─────────────┐
│   Worker    │
│  (Consumer) │
│  - 消费消息  │
│  - 处理文档  │
│  - 写DB     │
│  - 幂等处理  │
│  - DLQ      │
└─────────────┘
       │
       ▼
┌─────────────┐
│    Kafka    │
│  - Topic    │
│  - DLQ      │
└─────────────┘
```

---

## 🎯 第一部分：Gateway（网关，Go语言实现）

### 技术栈（Technology Stack）
- **Go 1.21+**
- **Gin/Fiber** (HTTP框架/Framework)
- **go-redis** (Redis客户端/Client)
- **gorm/pgx** (PostgreSQL客户端/Client)
- **prometheus/client_golang** (指标导出/Metrics Export)
- **opentelemetry-go** (分布式追踪/Distributed Tracing)

### 功能模块

#### 1.1 HTTP API端点（Endpoint）

**GET /health**
- **目的**：健康检查（Health Check），用于Kubernetes（K8s）的readiness（就绪探针）/liveness（存活探针）探针（Probe）
- **实现**：返回200 OK，可包含DB（数据库/Database）、Redis连接状态
- **面试问题**：
  - Q: 为什么需要健康检查（Health Check）？
  - A: Kubernetes（K8s）需要知道服务（Service）是否就绪（Ready），避免将流量（Traffic）路由（Route）到未准备好的实例（Instance）
  - Q: health（健康）和readiness（就绪）的区别？
  - A: liveness（存活探针）：服务是否在运行；readiness（就绪探针）：服务是否准备好接收流量（Traffic）

**POST /chat**
- **目的**：聊天接口（Chat Interface），模拟AI（人工智能/Artificial Intelligence）对话
- **实现**：初期可mock（模拟/Mock）返回，后续可对接OpenAI/Claude等
- **面试问题**：
  - Q: 为什么先mock（模拟）？
  - A: MVP（最小可行产品/Minimum Viable Product）阶段先保证架构（Architecture）完整，后续替换实现不影响其他组件（Component）
  - Trade-off（权衡）：快速验证 vs 真实功能

**GET /search**
- **目的**：文档搜索（Document Search），带分页（Pagination）
- **实现**：查询chunks表，支持关键词搜索，使用Redis缓存（Cache）
- **参数（Parameter）**：query（查询）, page（页码）, page_size（每页大小）
- **面试问题**：
  - Q: 为什么用分页（Pagination）？
  - A: 避免一次性返回大量数据，减少内存（Memory）占用和网络传输（Network Transmission）
  - Q: 分页的offset（偏移量）和cursor（游标）有什么区别？
  - A: offset在深分页时性能差（需要跳过N条），cursor基于游标（Cursor）更高效

**POST /index**
- **目的**：异步（Asynchronous）索引（Index）文档
- **实现**：接收文档，写入documents表（状态QUEUED），发送Kafka消息（Message）
- **面试问题**：
  - Q: 为什么异步（Asynchronous）？
  - A: 文档处理可能耗时（embedding（嵌入向量）、分块（Chunk）等），异步避免阻塞（Block）用户请求（Request）
  - Trade-off（权衡）：响应快 vs 最终一致性（Eventually Consistency，需要轮询/Polling状态）

#### 1.2 限流（Rate Limiting）

**技术**：Redis + Token Bucket（令牌桶）/ Sliding Window（滑动窗口）
- **按API Key（API密钥）限流**：不同key有不同的限制
- **返回429状态码（HTTP 429 Too Many Requests）**：请求过多
- **Retry-After头（Header）**：告知客户端（Client）何时可重试（Retry）

**面试问题**：
- Q: 为什么用Redis实现限流（Rate Limiting）？
  - A: 分布式环境（Distributed Environment）下需要共享状态（Shared State），Redis单线程模型（Single-threaded Model）保证原子性（Atomicity），性能好
- Q: Token Bucket（令牌桶）vs Sliding Window（滑动窗口）的区别？
  - A: Token Bucket允许突发流量（Burst Traffic，积攒token），Sliding Window更平滑但限制更严格
- Q: 如何防止Redis单点故障（Single Point of Failure，SPOF）？
  - A: Redis Sentinel（哨兵）/Cluster（集群），但限流可以降级（Degradation，允许通过或本地限流）
- Trade-off（权衡）：精确性（Accuracy）vs 性能（Performance，精确限流需要更多Redis操作）

#### 1.3 缓存（Cache）- Cache-Aside模式

**技术**：Redis + TTL（Time To Live，生存时间）+ Jitter（随机抖动）
- **缓存（Cache）search结果**：相同query返回缓存
- **TTL + Jitter**：避免缓存雪崩（Cache Avalanche，同时过期导致大量请求打DB）

**面试问题**：
- Q: 为什么用Cache-Aside（旁路缓存）而不是Write-Through（写穿）？
  - A: Cache-Aside更灵活，允许缓存（Cache）和DB（数据库）不一致（Inconsistency），适合读多写少场景
- Q: 什么是缓存雪崩（Cache Avalanche）？如何避免？
  - A: 大量key同时过期（Expire）导致请求全部打DB；方法：TTL+随机抖动（Jitter）、多级缓存（Multi-level Cache）、热点数据（Hot Data）永不过期
- Q: 缓存穿透（Cache Penetration）怎么处理？
  - A: 布隆过滤器（Bloom Filter）、缓存空值（Cache Null Object，null对象）
- Q: 缓存击穿（Cache Breakdown，热点key过期）？
  - A: 互斥锁（Mutex Lock，分布式锁/Distributed Lock）、永不过期+异步刷新（Asynchronous Refresh）

---

## 🗄️ 第二部分：PostgreSQL数据库（Database）

### 技术栈（Technology Stack）
- **PostgreSQL 14+**
- **golang-migrate / migrate** (数据库迁移工具/Database Migration Tool)
- **gorm** (ORM，对象关系映射/Object-Relational Mapping) 或 **pgx** (原生驱动/Native Driver，性能更好)

### 数据表（Table）设计

#### 2.1 documents表
```sql
- id (UUID/Serial，唯一标识符/序列号)
- status (ENUM枚举: QUEUED队列中, PROCESSING处理中, READY就绪, FAILED失败)
- content (TEXT文本)
- created_at创建时间, updated_at更新时间
- error_message (TEXT, nullable可空)
```

**面试问题**：
- Q: 为什么用ENUM（枚举）而不是字符串（String）？
  - A: 数据库层面约束（Constraint），防止无效状态（Invalid State），查询性能（Query Performance）更好
- Q: QUEUED（队列中）状态的作用？
  - A: 表示已接收但未处理，便于追踪（Tracking）和重试（Retry）

#### 2.2 chunks表（文档块表）
```sql
- id (UUID/Serial)
- document_id (FK外键/Foreign Key to documents)
- content (TEXT)
- embedding (VECTOR向量, 可选，如果要做向量搜索/Vector Search)
- chunk_index (INT索引)
- created_at
```

**面试问题**：
- Q: 为什么要分chunk（分块）？
  - A: 大文档分段处理，便于搜索和embedding（嵌入向量，有长度限制）
- Q: 如何设计chunk大小？
  - A: 平衡语义完整性（Semantic Integrity，不能太小）和处理效率（Processing Efficiency，不能太大），通常512-2048 tokens（标记）

#### 2.3 requests表（请求表，可选，但推荐）
```sql
- id (UUID)
- api_key (TEXT, 索引/Index)
- endpoint (TEXT端点)
- method (TEXT方法)
- status_code (INT状态码)
- latency_ms (INT延迟毫秒)
- created_at (TIMESTAMP时间戳, 索引/Index)
```

**面试问题**：
- Q: 为什么要记录请求（Request）？
  - A: 便于分析性能（Performance Analysis）、排查问题（Troubleshooting）、做监控告警（Monitoring & Alerting）
- Q: 如何优化requests表查询（Query Optimization）？
  - A: 按时间分区（Partitioning）、索引（Index，api_key, created_at）、归档旧数据（Archive Old Data）

#### 2.4 Migration（数据库迁移）管理

**技术**：golang-migrate

**面试问题**：
- Q: 为什么需要Migration（迁移）？
  - A: 版本控制（Version Control）数据库结构（Database Schema），团队协作（Team Collaboration）、回滚（Rollback）、环境一致性（Environment Consistency）
- Q: Migration的best practice（最佳实践）？
  - A: 可回滚（Reversible）、幂等性（Idempotency）、小步迭代（Small Steps Iteration）、测试环境先验证（Test Environment Validation）

---

## 🔴 第三部分：Redis

### 技术栈（Technology Stack）
- **Redis 7+**
- **go-redis/redis/v9** (Go客户端/Client)

### 功能实现

#### 3.1 Cache-Aside（旁路缓存）缓存
- Key格式：`search:{query_hash查询哈希}:{page页码}`
- Value（值）：JSON序列化（Serialization）的搜索结果
- TTL（生存时间）：5分钟 + 随机0-60秒jitter（抖动）

#### 3.2 Rate Limiting（限流）
- Key格式：`ratelimit:{api_key}:{window时间窗口}` (如按分钟：`ratelimit:key123:202401011200`)
- 方法1：INCR（递增）+ EXPIRE（过期，简单计数器/Counter）
- 方法2：Lua脚本（Lua Script）实现Token Bucket（令牌桶，更精确）

**面试问题**：
- Q: 为什么Redis用Lua脚本（Lua Script）？
  - A: 原子性操作（Atomic Operation），避免网络往返（Network Round-trip），减少竞态条件（Race Condition）
- Q: Redis持久化策略（Persistence Strategy）？
  - A: RDB（快照/Snapshot）+ AOF（追加日志/Append Only File），限流数据可以只存内存（Memory）

---

## 📨 第四部分：Kafka异步（Asynchronous）处理

### 技术栈（Technology Stack）
- **Kafka 3.0+**
- **confluent-kafka-go / sarama** (Go客户端/Client)
- **kafka-go** (更简洁的库，推荐新手)

### 流程设计

#### 4.1 Producer（生产者，Gateway）
- Topic（主题）: `document-index`
- Message（消息）格式：
  ```json
  {
    "event_id": "uuid（唯一标识）",
    "document_id": "uuid",
    "content": "...",
    "timestamp": "2024-01-01T00:00:00Z（时间戳）"
  }
  ```

#### 4.2 Consumer（消费者，Worker）
- 消费（Consume）`document-index` topic（主题）
- 处理逻辑：
  1. 检查幂等性（Idempotency，event_id去重表/Deduplication Table）
  2. 处理文档（分块/Chunk、embedding嵌入向量等）
  3. 更新documents状态为READY（就绪）
  4. 写入chunks表
  5. 失败则重试（Retry），超过N次进入DLQ（死信队列）

#### 4.3 幂等性（Idempotency）保证

**方法1：事件去重表（Event Deduplication Table）**
```sql
CREATE TABLE event_log (
  event_id UUID PRIMARY KEY（主键）,
  processed_at TIMESTAMP（处理时间）,
  status TEXT（状态）
);
```

**方法2：唯一约束（Unique Constraint）+ 状态机（State Machine）**
- documents表event_id唯一约束
- 状态转换（State Transition）：QUEUED → PROCESSING → READY/FAILED

**面试问题**：
- Q: 为什么需要幂等性（Idempotency）？
  - A: Kafka可能重复投递（Duplicate Delivery，at-least-once语义/Semantics），幂等保证处理结果一致（Consistent Result）
- Q: 如何实现幂等？
  - A: 唯一键约束（Unique Key Constraint）、去重表（Deduplication Table）、幂等键（Idempotency Key）
- Q: at-least-once（至少一次）vs exactly-once（精确一次）？
  - A: at-least-once简单但需要幂等，exactly-once复杂但保证精确一次（Exactly Once）

#### 4.4 重试（Retry）与DLQ（Dead Letter Queue，死信队列）

- **重试策略（Retry Strategy）**：指数退避（Exponential Backoff，1s, 2s, 4s, 8s...）
- **DLQ触发条件**：失败超过N次（如3次）
- **DLQ Topic（主题）**：`document-index-dlq`

**面试问题**：
- Q: 为什么需要DLQ（死信队列）？
  - A: 防止坏消息（Bad Message）阻塞正常处理，便于后续人工排查（Manual Investigation）
- Q: 重试策略（Retry Strategy）如何设计？
  - A: 指数退避（Exponential Backoff）避免系统过载（System Overload），最大重试次数防止无限循环（Infinite Loop）
- Q: 如何保证消息顺序（Message Ordering）？
  - A: 单分区（Single Partition）或按key分区（Key-based Partitioning），但会影响并发性能（Concurrency Performance）

---

## 📊 第五部分：Observability（可观测性）

### 5.1 Prometheus Metrics（指标）

**技术栈**：`prometheus/client_golang`

**需要暴露的指标（Metrics）**：

1. **HTTP请求延迟直方图（HTTP Request Duration Histogram）**
   - `http_request_duration_seconds{endpoint端点, method方法, status_code状态码}`
   - Buckets（桶）: [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]

2. **错误计数（Error Count）**
   - `http_requests_total{endpoint, method, status_code}`
   - `http_errors_total{endpoint, error_type错误类型}`

3. **缓存命中率（Cache Hit Rate）**
   - `cache_hits_total{operation操作}`
   - `cache_misses_total{operation}`
   - `cache_hit_rate = hits / (hits + misses)`

4. **Kafka消息数（Kafka Message Count）**
   - `kafka_messages_produced_total{topic主题}`
   - `kafka_messages_consumed_total{topic}`
   - `kafka_consumer_lag` (消费延迟/Consumption Lag)

**面试问题**：
- Q: 为什么用直方图（Histogram）而不是平均值（Average）？
  - A: 直方图可以计算分位数（Quantile，p50中位数, p95, p99），平均值会掩盖长尾问题（Long Tail Problem）
- Q: 如何选择Bucket（桶）？
  - A: 根据业务场景（Business Scenario），覆盖常见延迟范围，兼顾精度（Precision）和存储（Storage）
- Q: Metrics（指标）太多会影响性能吗？
  - A: 会，需要控制标签基数（Label Cardinality），避免高基数标签（High Cardinality Labels）

### 5.2 Grafana Dashboard（仪表板）

**最少4个Panel（面板）**：
1. **QPS (Queries Per Second，每秒查询数)**：`rate(http_requests_total[1m])`
2. **P95延迟（P95 Latency，95分位延迟）**：`histogram_quantile(0.95, http_request_duration_seconds_bucket)`
3. **错误率（Error Rate）**：`rate(http_errors_total[1m]) / rate(http_requests_total[1m])`
4. **缓存命中率（Cache Hit Rate）**：`rate(cache_hits_total[1m]) / (rate(cache_hits_total[1m]) + rate(cache_misses_total[1m]))`

**面试问题**：
- Q: 为什么关注P95而不是平均值（Average）？
  - A: P95反映大多数用户的体验（User Experience），平均值容易被异常值（Outlier）影响
- Q: 如何设置告警（Alerting）？
  - A: Prometheus Alertmanager（告警管理器），规则如：错误率>1%、P95延迟>500ms

### 5.3 OpenTelemetry Tracing（分布式追踪，加分项）

**技术栈**：`go.opentelemetry.io/otel`

**追踪链路（Trace Chain）**：
```
Gateway (HTTP) → DB查询（Query） → Kafka Producer（生产者） → Kafka Consumer（消费者） → Worker处理 → DB写入（Write）
```

**面试问题**：
- Q: Trace（追踪）vs Log（日志）vs Metric（指标）的区别？
  - A: 
    - Log：事件记录（Event Logging），详细但量大
    - Metric：聚合数值（Aggregated Value），趋势分析（Trend Analysis）
    - Trace：请求全链路（Full Request Chain），定位瓶颈（Bottleneck）
- Q: 如何减少Trace开销（Overhead）？
  - A: 采样率（Sampling Rate，如1%）、异步上报（Async Reporting）、批量发送（Batch Sending）
- Q: Trace的存储成本（Storage Cost）？
  - A: 高，需要采样（Sampling）和TTL策略

---

## 🐳 第六部分：Docker Compose（容器编排）一键运行

### 技术栈（Technology Stack）
- **Docker Compose v2**
- 需要编排的服务（Services）：
  - Gateway (Go服务)
  - Worker (Go服务)
  - PostgreSQL
  - Redis
  - Kafka (+ Zookeeper 或 KRaft模式/Mode)
  - Prometheus
  - Grafana

### docker-compose.yml结构

**面试问题**：
- Q: 为什么用Docker Compose？
  - A: 本地开发环境一致性（Environment Consistency），一键启动所有依赖（Dependencies）
- Q: 生产环境（Production Environment）也用Compose吗？
  - A: 通常不用，用Kubernetes等编排系统（Orchestration System）
- Q: 如何配置服务依赖（Service Dependencies，启动顺序/Startup Order）？
  - A: `depends_on` + healthcheck（健康检查），或使用wait脚本（Wait Script）

---

## ☸️ 第七部分：Kubernetes（K8s）部署（加分项）

### 技术栈（Technology Stack）
- **kind / minikube** (本地K8s集群/Local K8s Cluster)
- **kubectl** (Kubernetes命令行工具)
- 需要部署（Deploy）：
  - Gateway Deployment（部署）+ Service（服务）
  - Worker Deployment
  - ConfigMap（配置映射）
  - Secret（密钥，敏感信息）

### 关键配置（Key Configuration）

**Requests（请求资源）/Limits（资源限制）**：
```yaml
resources:
  requests:
    cpu: "100m"
    memory: "128Mi"
  limits:
    cpu: "500m"
    memory: "512Mi"
```

**Readiness Probe（就绪探针）**：
```yaml
readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5（初始延迟秒）
  periodSeconds: 10（检查周期秒）
```

**面试问题**：
- Q: Requests（请求资源）vs Limits（资源限制）的区别？
  - A: Requests用于调度（Scheduling，保证资源/Guaranteed Resources），Limits用于限制（防止超用/Prevent Overuse）
- Q: 如何设置合适的资源（Resource）？
  - A: 监控实际使用量（Actual Usage），设置requests为平均使用（Average Usage），limits为峰值（Peak）
- Q: Readiness（就绪）vs Liveness（存活）的区别？
  - A: Liveness失败会重启容器（Restart Container），Readiness失败只是不接收流量（Don't Receive Traffic）

---

## 🔌 第八部分：gRPC服务（加分项）

### 技术栈（Technology Stack）
- **gRPC-Go**
- **protobuf** (Protocol Buffers，定义服务接口/Define Service Interface)

### 实现
- **服务（Service）**：EmbeddingsService（嵌入向量服务）
- **方法（Method）**：`GenerateEmbedding(text string) -> embedding []float32`
- Gateway通过gRPC调用内部embed（嵌入向量）服务

**面试问题**：
- Q: 为什么用gRPC而不是REST？
  - A: 
    - gRPC性能更好（HTTP/2、二进制/Binary、流式/Streaming）
    - 强类型（Strong Typing，protobuf）
    - 适合内部服务调用（Internal Service Call）
- Trade-off（权衡）：
  - gRPC：性能好但浏览器不支持（Browser Support）
  - REST：通用（Universal）但性能差
- Q: gRPC的流式（Streaming）有什么优势？
  - A: 双向流（Bidirectional Stream）、服务器推送（Server Push）、减少延迟（Reduce Latency）

---

## 📚 学习路径建议

### Phase 1: 基础搭建（1-2天）
1. 搭建Go项目结构（Project Structure）
2. 实现Gateway基础HTTP服务（/health健康检查, /chat mock模拟）
3. Docker Compose搭建Postgres + Redis

### Phase 2: 核心功能（2-3天）
4. 实现/search和/index端点（Endpoint）
5. Redis缓存（Cache）和限流（Rate Limiting）
6. Postgres表设计（Table Design）和Migration（迁移）

### Phase 3: 异步处理（2-3天）
7. Kafka Producer（生产者，Gateway发送消息）
8. Kafka Consumer（消费者，Worker处理）
9. 幂等性（Idempotency）和重试机制（Retry Mechanism）
10. DLQ（死信队列）实现

### Phase 4: 可观测性（Observability，1-2天）
11. Prometheus Metrics（指标）
12. Grafana Dashboard（仪表板）
13. （可选）OpenTelemetry Tracing（分布式追踪）

### Phase 5: 部署（Deployment）和优化（Optimization，1-2天）
14. Docker Compose完善
15. Kubernetes部署
16. gRPC服务
17. README文档

---

## 🎯 面试重点准备

### 技术深度问题
1. **限流算法对比（Rate Limiting Algorithm Comparison）**：Token Bucket（令牌桶）vs Sliding Window（滑动窗口）vs Leaky Bucket（漏桶）
2. **缓存策略（Cache Strategy）**：Cache-Aside（旁路缓存）vs Write-Through（写穿）vs Write-Back（写回）
3. **消息队列（Message Queue）**：Kafka vs RabbitMQ vs Redis Stream（流）
4. **一致性（Consistency）**：最终一致性（Eventually Consistency）vs 强一致性（Strong Consistency），何时用哪个
5. **可扩展性（Scalability）**：水平扩展（Horizontal Scaling）vs 垂直扩展（Vertical Scaling）

### 架构设计问题（Architecture Design）
1. **如何保证高可用（High Availability，HA）？**
   - 多实例部署（Multi-instance Deployment）、健康检查（Health Check）、故障转移（Failover）
2. **如何处理高并发（High Concurrency）？**
   - 限流（Rate Limiting）、缓存（Cache）、异步（Async）、水平扩展（Horizontal Scaling）
3. **数据一致性（Data Consistency）如何保证？**
   - 分布式事务（Distributed Transaction）、最终一致性（Eventually Consistency）、补偿机制（Compensation Mechanism）

### 故障排查问题（Troubleshooting）
1. **P95延迟（P95 Latency）突然升高，如何排查？**
   - 看Trace（追踪）定位慢请求（Slow Request） → 检查DB慢查询（Slow Query） → 检查缓存命中率（Cache Hit Rate）
2. **大量429错误（HTTP 429 Too Many Requests），如何处理？**
   - 检查限流配置（Rate Limit Configuration） → 看是否是恶意请求（Malicious Request） → 考虑提升限流阈值（Threshold）
3. **Kafka消费延迟（Consumption Lag），如何解决？**
   - 增加消费者实例（Consumer Instances） → 检查处理逻辑是否慢 → 考虑分片（Sharding）

---

## 📝 下一步行动（Next Steps）

1. **确认技术栈选择（Technology Stack Selection）**：是否有偏好的库（Library，如Gin vs Fiber）
2. **开始Phase 1**：搭建基础项目结构（Project Structure）
3. **逐步实现（Iterative Implementation）**：每完成一个模块（Module），测试并记录遇到的问题

准备好后告诉我，我们可以从Phase 1开始逐步实现！
