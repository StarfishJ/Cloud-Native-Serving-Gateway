# 简历项目描述建议

## 📋 项目对比分析

### 你现有的项目

1. **SafePath** (Sep 2025 – Oct 2025)
   - 技术栈：Spring Boot, React, Go, PostgreSQL/PostGIS, ML
   - 亮点：gRPC、K8s、Prometheus、Grafana
   - 类型：**业务应用**（地图 + ML 模型）

2. **E-Commerce Microservices** (Apr 2025 – Jun 2025)
   - 技术栈：Next.js, Express, AWS, MongoDB, Redis
   - 亮点：微服务、Docker、ECS Fargate、CI/CD
   - 类型：**AWS 云原生应用**

3. **Music Recommender** (March 2025)
   - 技术栈：Next.js, PyTorch, Flask, Azure
   - 类型：**Hackathon 项目**（相对简单）

### Cloud-Native Serving Gateway 项目

- **技术栈**：Go, Gin, Kafka, gRPC, PostgreSQL, Redis, Prometheus, Grafana, Kubernetes
- **亮点**：异步架构、消息队列、微服务、监控体系
- **类型**：**基础设施/架构项目**（更偏向后端工程和系统设计）

---

## 🎯 替换建议

### 推荐方案：替换 Music Recommender

**理由**：
1. ✅ **项目质量更高**：Gateway 项目比 Hackathon 项目更完整、更专业
2. ✅ **技术栈互补**：Gateway 展示的是"基础设施/架构"能力，与 SafePath（业务应用）和 E-Commerce（AWS 云服务）形成很好的互补
3. ✅ **时间线合理**：可以放在 2025 年任意时间段，建议放在 E-Commerce 之后（如 Jul 2025 – Sep 2025）

### 不推荐替换 SafePath 或 E-Commerce

**SafePath**：
- 已经有 gRPC、K8s、Prometheus、Grafana，但更偏向"业务应用"
- Gateway 项目更偏向"基础设施"，两者可以互补展示不同能力

**E-Commerce**：
- 展示的是 AWS 生态（ECS、S3、CloudFront）
- Gateway 展示的是"自建基础设施"（Kafka、自建 K8s）
- 两者展示不同的云原生能力

---

## 📝 简历描述（推荐版本）

### 版本 1：详细版（适合简历空间充足）

```
Cloud-Native Serving Gateway | Go, Kafka, gRPC, Kubernetes Jul 2025 – Sep 2025
• Designed and implemented a high-performance document serving gateway with asynchronous processing 
  pipeline using Go (Gin), Kafka message queue, and gRPC microservices architecture.
• Built a distributed worker system that processes documents asynchronously: chunking, embedding 
  generation via gRPC service, and storing vectors in PostgreSQL with idempotency guarantees.
• Implemented Token Bucket rate limiting (Redis + Lua scripts), Cache-Aside pattern with TTL jitter 
  to prevent cache stampede, reducing API response time by 40% under high load.
• Deployed on Kubernetes with Deployments, Services, ConfigMaps, and StatefulSets; integrated 
  Prometheus metrics and Grafana dashboards for real-time monitoring.
• Achieved 460+ QPS with P95 latency < 5ms under k6 load testing (50 concurrent users), 
  demonstrating system stability and rate limiting effectiveness.
```

### 版本 2：简洁版（适合简历空间有限）

```
Cloud-Native Serving Gateway | Go, Kafka, gRPC, Kubernetes Jul 2025 – Sep 2025
• Built a high-performance document gateway with async processing (Kafka + Worker) and gRPC 
  microservices; implemented Token Bucket rate limiting and Redis caching, reducing API latency by 40%.
• Deployed on Kubernetes with Prometheus/Grafana monitoring; achieved 460+ QPS with P95 < 5ms 
  under k6 load testing.
```

### 版本 3：技术栈突出版（适合强调技术）

```
Cloud-Native Serving Gateway | Go, Kafka, gRPC, PostgreSQL, Redis, K8s Jul 2025 – Sep 2025
• Designed async document processing pipeline: Gateway (Gin) → Kafka → Worker → gRPC Embeddings 
  Service → PostgreSQL, with idempotency and retry mechanisms.
• Implemented rate limiting (Redis Token Bucket), caching (Cache-Aside + TTL jitter), and 
  comprehensive observability (Prometheus + Grafana).
• Kubernetes deployment with health probes; k6 load testing: 460+ QPS, P95 < 5ms.
```

---

## 🎨 简历布局建议

### 如果保留所有 4 个项目：

```
Projects

SafePath: AI Safety Route App | Spring Boot, React, Go, PostgreSQL/PostGIS, ML
Sep 2025 – Oct 2025
• [现有描述...]

Cloud-Native Serving Gateway | Go, Kafka, gRPC, Kubernetes
Jul 2025 – Sep 2025
• [新项目描述...]

E-Commerce Microservices Platform | Next.js, Express, AWS, MongoDB, Redis
Apr 2025 – Jun 2025
• [现有描述...]

Scene-Based Music Recommender (Hackathon) | Next.js, PyTorch, Flask, Azure
March 2025
• [现有描述...]
```

### 如果替换 Music Recommender（推荐）：

```
Projects

SafePath: AI Safety Route App | Spring Boot, React, Go, PostgreSQL/PostGIS, ML
Sep 2025 – Oct 2025
• [现有描述...]

Cloud-Native Serving Gateway | Go, Kafka, gRPC, Kubernetes
Jul 2025 – Sep 2025
• [新项目描述...]

E-Commerce Microservices Platform | Next.js, Express, AWS, MongoDB, Redis
Apr 2025 – Jun 2025
• [现有描述...]
```

---

## 💡 项目亮点对比

| 项目 | 技术栈 | 架构能力 | 云原生 | 监控 | 压测 |
|------|--------|---------|--------|------|------|
| **SafePath** | Spring Boot, Go, React | ✅ | ✅ K8s | ✅ Prometheus/Grafana | ❌ |
| **Gateway** | Go, Kafka, gRPC | ✅✅ | ✅✅ K8s | ✅✅ Prometheus/Grafana | ✅✅ k6 |
| **E-Commerce** | Next.js, Express, AWS | ✅ | ✅✅ AWS | ✅ CloudWatch | ❌ |
| **Music Recommender** | Next.js, Flask, Azure | ⚠️ | ⚠️ | ❌ | ❌ |

**结论**：Gateway 项目在**架构设计、消息队列、监控体系、性能测试**方面都是最强的。

---

## 🎯 最终建议

### 推荐操作

1. **替换 Music Recommender**
   - Gateway 项目质量明显更高
   - 展示更完整的后端工程能力

2. **时间线安排**
   - 建议放在 **Jul 2025 – Sep 2025**（在 E-Commerce 之后，SafePath 之前）
   - 或者放在 **Nov 2025 – Dec 2025**（在 SafePath 之后）

3. **描述选择**
   - 如果简历空间充足：用**版本 1（详细版）**
   - 如果简历空间有限：用**版本 2（简洁版）**
   - 如果想突出技术栈：用**版本 3（技术栈突出版）**

### 不推荐操作

- ❌ 不要替换 SafePath（两者互补，展示不同能力）
- ❌ 不要替换 E-Commerce（展示 AWS 能力，与 Gateway 的"自建基础设施"互补）

---

## 📊 项目组合优势

保留 **SafePath + Gateway + E-Commerce** 的组合，可以展示：

1. **SafePath**：业务应用 + ML 模型 + 地图可视化
2. **Gateway**：基础设施 + 消息队列 + 微服务架构 + 性能优化
3. **E-Commerce**：AWS 云服务 + CI/CD + 微服务实践

这样的组合覆盖了：
- ✅ 业务应用开发
- ✅ 基础设施/架构设计
- ✅ 云原生实践（自建 K8s + AWS）
- ✅ 监控和可观测性
- ✅ 性能优化和压测

**非常全面！**

