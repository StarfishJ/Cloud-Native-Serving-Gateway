# Kubernetes 部署指南

## 前置要求

### 选项 1: 使用 Docker Desktop Kubernetes（推荐，最简单）

1. **启用 Docker Desktop Kubernetes**
   - 打开 Docker Desktop
   - 进入 Settings → Kubernetes
   - 勾选 "Enable Kubernetes"
   - 点击 "Apply & Restart"
   - 等待 Kubernetes 启动（状态显示为绿色）

2. **验证安装**
   ```powershell
   kubectl cluster-info
   kubectl get nodes
   ```

### 选项 2: 安装 kind（Kubernetes in Docker）

1. **安装 kind**
   ```powershell
   # 使用 Chocolatey
   choco install kind
   
   # 或使用 Go
   go install sigs.k8s.io/kind@latest
   ```

2. **创建集群**
   ```powershell
   kind create cluster --name gateway-cluster
   ```

3. **验证**
   ```powershell
   kubectl cluster-info
   ```

### 选项 3: 安装 minikube

1. **安装 minikube**
   ```powershell
   # 使用 Chocolatey
   choco install minikube
   ```

2. **启动集群**
   ```powershell
   minikube start
   ```

3. **验证**
   ```powershell
   kubectl cluster-info
   ```

## 部署步骤

### 步骤 1: 构建 Docker 镜像

```powershell
# 在项目根目录
docker-compose build gateway worker
```

### 步骤 2: 加载镜像到 Kubernetes（如果使用 kind 或 minikube）

**使用 kind:**
```powershell
kind load docker-image cloud-nativeservinggateway-gateway:latest --name gateway-cluster
kind load docker-image cloud-nativeservinggateway-worker:latest --name gateway-cluster
```

**使用 minikube:**
```powershell
minikube image load cloud-nativeservinggateway-gateway:latest
minikube image load cloud-nativeservinggateway-worker:latest
```

**使用 Docker Desktop:**
- 镜像已经在本地，无需额外操作

### 步骤 3: 部署到 Kubernetes

```powershell
# 进入 k8s 目录
cd k8s

# 1. 创建命名空间
kubectl apply -f namespace.yaml

# 2. 创建配置
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml

# 3. 部署数据库和中间件
kubectl apply -f postgres-deployment.yaml
kubectl apply -f postgres-service.yaml
kubectl apply -f redis-deployment.yaml
kubectl apply -f redis-service.yaml
kubectl apply -f kafka-deployment.yaml
kubectl apply -f kafka-service.yaml

# 4. 等待依赖服务就绪（约 30-60 秒）
Write-Host "等待依赖服务启动..." -ForegroundColor Yellow
Start-Sleep -Seconds 30

# 检查服务状态
kubectl get pods -n gateway-system

# 5. 创建 Kafka Topic
kubectl exec -it kafka-0 -n gateway-system -- kafka-topics --create --topic document-index --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1

# 6. 部署应用服务
kubectl apply -f worker-deployment.yaml
kubectl apply -f gateway-deployment.yaml
kubectl apply -f gateway-service.yaml

# 7. 查看部署状态
kubectl get pods -n gateway-system
kubectl get svc -n gateway-system
```

### 步骤 4: 验证部署

```powershell
# 查看所有 Pod 状态
kubectl get pods -n gateway-system

# 查看 Gateway Service
kubectl get svc gateway-service -n gateway-system

# 查看日志
kubectl logs -f deployment/gateway -n gateway-system
kubectl logs -f deployment/worker -n gateway-system
```

### 步骤 5: 访问服务

**方式 1: 端口转发（推荐）**
```powershell
kubectl port-forward svc/gateway-service 8080:80 -n gateway-system
```
然后访问：http://localhost:8080

**方式 2: 使用 LoadBalancer IP（如果支持）**
```powershell
kubectl get svc gateway-service -n gateway-system
# 使用 EXTERNAL-IP 访问
```

**方式 3: 使用 minikube service**
```powershell
minikube service gateway-service -n gateway-system
```

## 一键部署脚本

创建 `deploy.ps1` 脚本：

```powershell
# deploy.ps1
Write-Host "=== 开始部署到 Kubernetes ===" -ForegroundColor Green

# 检查集群
Write-Host "检查 Kubernetes 集群..." -ForegroundColor Yellow
kubectl cluster-info
if ($LASTEXITCODE -ne 0) {
    Write-Host "错误: 没有可用的 Kubernetes 集群！" -ForegroundColor Red
    Write-Host "请先启用 Docker Desktop Kubernetes 或安装 kind/minikube" -ForegroundColor Yellow
    exit 1
}

# 构建镜像
Write-Host "构建 Docker 镜像..." -ForegroundColor Yellow
docker-compose build gateway worker

# 部署资源
Write-Host "部署 Kubernetes 资源..." -ForegroundColor Yellow
kubectl apply -f namespace.yaml
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml
kubectl apply -f postgres-deployment.yaml
kubectl apply -f postgres-service.yaml
kubectl apply -f redis-deployment.yaml
kubectl apply -f redis-service.yaml
kubectl apply -f kafka-deployment.yaml
kubectl apply -f kafka-service.yaml

# 等待依赖就绪
Write-Host "等待依赖服务启动（30秒）..." -ForegroundColor Yellow
Start-Sleep -Seconds 30

# 创建 Kafka Topic
Write-Host "创建 Kafka Topic..." -ForegroundColor Yellow
kubectl exec -it kafka-0 -n gateway-system -- kafka-topics --create --topic document-index --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1 2>$null

# 部署应用
Write-Host "部署应用服务..." -ForegroundColor Yellow
kubectl apply -f worker-deployment.yaml
kubectl apply -f gateway-deployment.yaml
kubectl apply -f gateway-service.yaml

# 查看状态
Write-Host "`n=== 部署完成 ===" -ForegroundColor Green
Write-Host "查看 Pod 状态:" -ForegroundColor Cyan
kubectl get pods -n gateway-system

Write-Host "`n查看 Service:" -ForegroundColor Cyan
kubectl get svc -n gateway-system

Write-Host "`n访问服务:" -ForegroundColor Cyan
Write-Host "kubectl port-forward svc/gateway-service 8080:80 -n gateway-system" -ForegroundColor Yellow
```

## 清理资源

```powershell
# 删除所有资源
kubectl delete namespace gateway-system

# 或删除特定资源
kubectl delete -f .
```

## 常见问题

### 1. Pod 一直处于 Pending 状态
- 检查节点资源：`kubectl describe node`
- 检查 PVC：`kubectl get pvc -n gateway-system`

### 2. Pod 启动失败
- 查看日志：`kubectl logs <pod-name> -n gateway-system`
- 查看事件：`kubectl describe pod <pod-name> -n gateway-system`

### 3. 服务无法连接
- 检查 Service：`kubectl get svc -n gateway-system`
- 检查 Endpoints：`kubectl get endpoints -n gateway-system`

### 4. 镜像拉取失败
- 确保镜像已构建：`docker images | grep gateway`
- 如果使用 kind/minikube，确保已加载镜像

