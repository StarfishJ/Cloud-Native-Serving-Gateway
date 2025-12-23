# Kubernetes 一键部署脚本

Write-Host "=== 开始部署到 Kubernetes ===" -ForegroundColor Green
Write-Host ""

# 检查集群
Write-Host "1. 检查 Kubernetes 集群..." -ForegroundColor Yellow
try {
    $clusterInfo = kubectl cluster-info 2>&1
    if ($LASTEXITCODE -ne 0) {
        throw "集群不可用"
    }
    Write-Host "  ✓ Kubernetes 集群可用" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 错误: 没有可用的 Kubernetes 集群！" -ForegroundColor Red
    Write-Host ""
    Write-Host "请选择以下方式之一创建集群:" -ForegroundColor Yellow
    Write-Host "  1. Docker Desktop: Settings → Kubernetes → Enable Kubernetes" -ForegroundColor Cyan
    Write-Host "  2. 安装 kind: choco install kind" -ForegroundColor Cyan
    Write-Host "  3. 安装 minikube: choco install minikube" -ForegroundColor Cyan
    exit 1
}

# 检查当前目录
if (-not (Test-Path "namespace.yaml")) {
    Write-Host "错误: 请在 k8s 目录下运行此脚本" -ForegroundColor Red
    exit 1
}

# 构建镜像
Write-Host ""
Write-Host "2. 检查 Docker 镜像..." -ForegroundColor Yellow
$gatewayImage = docker images cloud-nativeservinggateway-gateway:latest -q
$workerImage = docker images cloud-nativeservinggateway-worker:latest -q

if (-not $gatewayImage -or -not $workerImage) {
    Write-Host "  构建 Docker 镜像..." -ForegroundColor Cyan
    Push-Location ..
    docker-compose build gateway worker
    Pop-Location
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  ✗ 镜像构建失败" -ForegroundColor Red
        exit 1
    }
    Write-Host "  ✓ 镜像构建完成" -ForegroundColor Green
} else {
    Write-Host "  ✓ 镜像已存在" -ForegroundColor Green
}

# 部署资源
Write-Host ""
Write-Host "3. 部署 Kubernetes 资源..." -ForegroundColor Yellow

Write-Host "  创建命名空间..." -ForegroundColor Cyan
kubectl apply -f namespace.yaml
if ($LASTEXITCODE -ne 0) { exit 1 }

Write-Host "  创建 ConfigMap 和 Secret..." -ForegroundColor Cyan
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml

Write-Host "  部署 PostgreSQL..." -ForegroundColor Cyan
kubectl apply -f postgres-deployment.yaml
kubectl apply -f postgres-service.yaml

Write-Host "  部署 Redis..." -ForegroundColor Cyan
kubectl apply -f redis-deployment.yaml
kubectl apply -f redis-service.yaml

Write-Host "  部署 Kafka 和 Zookeeper..." -ForegroundColor Cyan
kubectl apply -f kafka-deployment.yaml
kubectl apply -f kafka-service.yaml

# 等待依赖就绪
Write-Host ""
Write-Host "4. 等待依赖服务启动（30秒）..." -ForegroundColor Yellow
Start-Sleep -Seconds 30

# 检查 Pod 状态
Write-Host ""
Write-Host "5. 检查服务状态..." -ForegroundColor Yellow
kubectl get pods -n gateway-system

# 创建 Kafka Topic
Write-Host ""
Write-Host "6. 创建 Kafka Topic..." -ForegroundColor Yellow
$kafkaPod = kubectl get pods -n gateway-system -l app=kafka -o jsonpath='{.items[0].metadata.name}' 2>$null
if ($kafkaPod) {
    kubectl exec -it $kafkaPod -n gateway-system -- kafka-topics --create --topic document-index --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1 2>$null
    if ($LASTEXITCODE -eq 0) {
        Write-Host "  ✓ Topic 创建成功" -ForegroundColor Green
    } else {
        Write-Host "  ⚠ Topic 可能已存在" -ForegroundColor Yellow
    }
} else {
    Write-Host "  ⚠ Kafka Pod 未就绪，稍后手动创建 Topic" -ForegroundColor Yellow
}

# 部署应用
Write-Host ""
Write-Host "7. 部署应用服务..." -ForegroundColor Yellow
kubectl apply -f worker-deployment.yaml
kubectl apply -f gateway-deployment.yaml
kubectl apply -f gateway-service.yaml

# 等待应用启动
Write-Host ""
Write-Host "8. 等待应用启动（20秒）..." -ForegroundColor Yellow
Start-Sleep -Seconds 20

# 查看最终状态
Write-Host ""
Write-Host "=== 部署完成 ===" -ForegroundColor Green
Write-Host ""
Write-Host "Pod 状态:" -ForegroundColor Cyan
kubectl get pods -n gateway-system

Write-Host ""
Write-Host "Service 状态:" -ForegroundColor Cyan
kubectl get svc -n gateway-system

Write-Host ""
Write-Host "访问服务:" -ForegroundColor Cyan
Write-Host "  kubectl port-forward svc/gateway-service 8080:80 -n gateway-system" -ForegroundColor Yellow
Write-Host "  然后访问: http://localhost:8080" -ForegroundColor Yellow
Write-Host ""
Write-Host "查看日志:" -ForegroundColor Cyan
Write-Host "  kubectl logs -f deployment/gateway -n gateway-system" -ForegroundColor Yellow
Write-Host "  kubectl logs -f deployment/worker -n gateway-system" -ForegroundColor Yellow


