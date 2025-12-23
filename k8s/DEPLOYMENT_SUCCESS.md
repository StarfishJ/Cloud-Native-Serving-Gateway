# 🎉 Kubernetes 部署成功！

## 部署状态

所有服务已成功部署到 kind 集群：

### 应用服务
- ✅ Gateway: 2 个副本运行中
- ✅ Worker: 2 个副本运行中

### 数据库和中间件
- ✅ PostgreSQL: 运行中
- ✅ Redis: 运行中
- ✅ Kafka: 运行中
- ✅ Zookeeper: 运行中

## 访问服务

### 方式 1: 端口转发（当前已启动）

```powershell
# 如果端口转发已停止，重新启动：
kubectl port-forward svc/gateway-service 8080:80 -n gateway-system
```

然后访问：http://localhost:8080

### 方式 2: 查看服务信息

```powershell
kubectl get svc gateway-service -n gateway-system
```

## 常用命令

### 查看 Pod 状态
```powershell
kubectl get pods -n gateway-system
```

### 查看服务
```powershell
kubectl get svc -n gateway-system
```

### 查看日志
```powershell
# Gateway 日志
kubectl logs -f deployment/gateway -n gateway-system

# Worker 日志
kubectl logs -f deployment/worker -n gateway-system

# 查看所有 Pod 日志
kubectl logs -f -l app=gateway -n gateway-system
```

### 测试 API
```powershell
# 健康检查
Invoke-RestMethod -Uri "http://localhost:8080/health"

# 根路径
Invoke-RestMethod -Uri "http://localhost:8080/"

# 搜索
Invoke-RestMethod -Uri "http://localhost:8080/search?query=test"

# 索引文档
$body = @{ content = "Test document" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/index" -Method POST -Body $body -ContentType "application/json"
```

## 清理资源

```powershell
# 删除所有资源
kubectl delete namespace gateway-system

# 删除 kind 集群
kind delete cluster --name gateway-cluster
```

## 下一步

1. ✅ Kubernetes 部署完成
2. 可以继续实现其他功能（gRPC、OpenTelemetry 等）
3. 或者优化和测试现有功能


