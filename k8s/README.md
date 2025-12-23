# Kubernetes 部署指南

## 前置要求

1. **Kubernetes 集群**
   - 本地：使用 [kind](https://kind.sigs.k8s.io/) 或 [minikube](https://minikube.sigs.k8s.io/)
   - 云平台：GKE、EKS、AKS 等

2. **kubectl** 命令行工具

3. **Docker 镜像**
   - 需要先构建并推送镜像到镜像仓库，或使用本地镜像（kind/minikube）

## 部署步骤

### 1. 构建 Docker 镜像（本地测试）

如果使用 kind 或 minikube，需要先加载镜像：

```bash
# 构建镜像
docker-compose build gateway worker

# 使用 kind 加载镜像
kind load docker-image cloud-nativeservinggateway-gateway:latest
kind load docker-image cloud-nativeservinggateway-worker:latest

# 或使用 minikube 加载镜像
minikube image load cloud-nativeservinggateway-gateway:latest
minikube image load cloud-nativeservinggateway-worker:latest
```

### 2. 创建命名空间

```bash
kubectl apply -f k8s/namespace.yaml
```

### 3. 创建配置和密钥

```bash
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
```

### 4. 部署数据库和中间件

```bash
# 部署 PostgreSQL
kubectl apply -f k8s/postgres-deployment.yaml
kubectl apply -f k8s/postgres-service.yaml

# 部署 Redis
kubectl apply -f k8s/redis-deployment.yaml
kubectl apply -f k8s/redis-service.yaml

# 部署 Zookeeper 和 Kafka
kubectl apply -f k8s/kafka-deployment.yaml
kubectl apply -f k8s/kafka-service.yaml
```

### 5. 等待依赖服务就绪

```bash
# 等待 PostgreSQL 就绪
kubectl wait --for=condition=ready pod -l app=postgres -n gateway-system --timeout=300s

# 等待 Redis 就绪
kubectl wait --for=condition=ready pod -l app=redis -n gateway-system --timeout=300s

# 等待 Zookeeper 就绪
kubectl wait --for=condition=ready pod -l app=zookeeper -n gateway-system --timeout=300s

# 等待 Kafka 就绪
kubectl wait --for=condition=ready pod -l app=kafka -n gateway-system --timeout=300s
```

### 6. 创建 Kafka Topic

```bash
kubectl exec -it kafka-0 -n gateway-system -- kafka-topics --create \
  --topic document-index \
  --bootstrap-server localhost:9092 \
  --partitions 1 \
  --replication-factor 1
```

### 7. 部署应用服务

```bash
# 部署 Worker
kubectl apply -f k8s/worker-deployment.yaml

# 部署 Gateway
kubectl apply -f k8s/gateway-deployment.yaml
kubectl apply -f k8s/gateway-service.yaml
```

### 8. 验证部署

```bash
# 查看所有 Pod 状态
kubectl get pods -n gateway-system

# 查看 Gateway Service
kubectl get svc gateway-service -n gateway-system

# 查看 Gateway 日志
kubectl logs -f deployment/gateway -n gateway-system

# 查看 Worker 日志
kubectl logs -f deployment/worker -n gateway-system
```

### 9. 访问服务

```bash
# 端口转发（本地访问）
kubectl port-forward svc/gateway-service 8080:80 -n gateway-system

# 或使用 LoadBalancer 的外部 IP
kubectl get svc gateway-service -n gateway-system
```

然后访问：`http://localhost:8080`

## 一键部署

```bash
# 按顺序部署所有资源
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/postgres-deployment.yaml
kubectl apply -f k8s/postgres-service.yaml
kubectl apply -f k8s/redis-deployment.yaml
kubectl apply -f k8s/redis-service.yaml
kubectl apply -f k8s/kafka-deployment.yaml
kubectl apply -f k8s/kafka-service.yaml

# 等待依赖就绪
sleep 30

kubectl apply -f k8s/worker-deployment.yaml
kubectl apply -f k8s/gateway-deployment.yaml
kubectl apply -f k8s/gateway-service.yaml
```

## 清理资源

```bash
# 删除所有资源
kubectl delete namespace gateway-system

# 或逐个删除
kubectl delete -f k8s/
```

## 配置说明

### ConfigMap
- 存储非敏感配置（数据库地址、端口等）
- 修改后需要重启 Pod 才能生效

### Secret
- 存储敏感信息（密码等）
- 使用 base64 编码（生产环境建议使用加密）

### Deployment
- Gateway: 2 个副本，支持水平扩展
- Worker: 2 个副本，支持水平扩展
- 包含资源限制和健康检查

### Service
- Gateway: LoadBalancer 类型，对外暴露服务
- 其他服务: ClusterIP，仅集群内访问

## 生产环境建议

1. **使用持久化存储**
   - PostgreSQL 已配置 PVC
   - 生产环境建议使用云存储类

2. **配置 HPA（水平自动扩展）**
   ```yaml
   apiVersion: autoscaling/v2
   kind: HorizontalPodAutoscaler
   metadata:
     name: gateway-hpa
   spec:
     scaleTargetRef:
       apiVersion: apps/v1
       kind: Deployment
       name: gateway
     minReplicas: 2
     maxReplicas: 10
     metrics:
     - type: Resource
       resource:
         name: cpu
         target:
           type: Utilization
           averageUtilization: 70
   ```

3. **使用 Ingress**
   - 配置域名和 TLS 证书
   - 替代 LoadBalancer

4. **监控和告警**
   - 集成 Prometheus Operator
   - 配置 AlertManager

5. **使用 Helm Chart**
   - 便于管理和版本控制
   - 支持参数化配置

