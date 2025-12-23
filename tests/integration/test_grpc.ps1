# 测试 gRPC 集成流程

Write-Host "=== 测试 gRPC 集成流程 ===" -ForegroundColor Green
Write-Host ""

# 1. 检查服务是否运行
Write-Host "1. 检查服务状态..." -ForegroundColor Cyan
$services = docker-compose ps --services --filter "status=running"
$requiredServices = @("gateway", "postgres", "redis", "kafka", "embeddings", "worker")

foreach ($service in $requiredServices) {
    if ($services -contains $service) {
        Write-Host "  ✅ $service 正在运行" -ForegroundColor Green
    } else {
        Write-Host "  ❌ $service 未运行" -ForegroundColor Red
    }
}

Write-Host ""

# 2. 测试 Gateway 健康检查
Write-Host "2. 测试 Gateway 健康检查..." -ForegroundColor Cyan
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing -TimeoutSec 5
    if ($response.StatusCode -eq 200) {
        Write-Host "  ✅ Gateway 健康检查通过" -ForegroundColor Green
        $health = $response.Content | ConvertFrom-Json
        Write-Host "     状态: $($health.status)" -ForegroundColor White
    }
} catch {
    Write-Host "  ❌ Gateway 健康检查失败: $_" -ForegroundColor Red
}

Write-Host ""

# 3. 发送索引请求
Write-Host "3. 发送索引请求..." -ForegroundColor Cyan
$testDocument = @{
    title = "测试文档 - gRPC 集成"
    content = "这是一个用于测试 gRPC 集成的文档。我们将验证 Worker 能够正确调用 Embeddings 服务生成向量。内容需要足够长以便分块处理。这段内容包含了足够的信息来测试文档分块和向量生成的功能。"
} | ConvertTo-Json

try {
    $indexResponse = Invoke-WebRequest -Uri "http://localhost:8080/index" `
        -Method POST `
        -ContentType "application/json" `
        -Body $testDocument `
        -UseBasicParsing `
        -TimeoutSec 10
    
    if ($indexResponse.StatusCode -eq 200) {
        Write-Host "  ✅ 索引请求成功" -ForegroundColor Green
        $result = $indexResponse.Content | ConvertFrom-Json
        Write-Host "     文档 ID: $($result.document_id)" -ForegroundColor White
        Write-Host "     状态: $($result.status)" -ForegroundColor White
    }
} catch {
    Write-Host "  ❌ 索引请求失败: $_" -ForegroundColor Red
}

Write-Host ""

# 4. 等待处理（查看日志）
Write-Host "4. 等待 Worker 处理（查看日志）..." -ForegroundColor Cyan
Write-Host "   等待 5 秒让 Worker 处理消息..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

Write-Host ""

# 5. 查看 Worker 日志
Write-Host "5. 查看最近的 Worker 日志..." -ForegroundColor Cyan
$workerLogs = docker-compose logs --tail=20 worker 2>&1
if ($workerLogs -match "Generated embedding" -or $workerLogs -match "gRPC" -or $workerLogs -match "embedding") {
    Write-Host "  ✅ 检测到向量生成相关日志" -ForegroundColor Green
    $workerLogs | Select-String -Pattern "embedding|gRPC|vector|chunk" | Select-Object -First 5 | ForEach-Object {
        Write-Host "     $_" -ForegroundColor White
    }
} else {
    Write-Host "  ⚠️  未检测到向量生成相关日志" -ForegroundColor Yellow
    Write-Host "     最近日志:" -ForegroundColor White
    $workerLogs | Select-Object -Last 5 | ForEach-Object {
        Write-Host "     $_" -ForegroundColor White
    }
}

Write-Host ""

# 6. 查看 Embeddings 服务日志
Write-Host "6. 查看 Embeddings 服务日志..." -ForegroundColor Cyan
$embeddingsLogs = docker-compose logs --tail=10 embeddings 2>&1
if ($embeddingsLogs -match "收到生成向量请求") {
    Write-Host "  ✅ Embeddings 服务收到请求" -ForegroundColor Green
    $embeddingsLogs | Select-String -Pattern "收到|生成向量" | Select-Object -First 3 | ForEach-Object {
        Write-Host "     $_" -ForegroundColor White
    }
} else {
    Write-Host "  ⚠️  未检测到请求日志" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=== 测试完成 ===" -ForegroundColor Green
Write-Host ""
Write-Host "提示：" -ForegroundColor Cyan
Write-Host "  - 如果服务未运行，请执行: docker-compose up -d" -ForegroundColor White
Write-Host "  - 查看实时日志: docker-compose logs -f worker embeddings" -ForegroundColor White
Write-Host "  - 查看数据库: docker-compose exec postgres psql -U postgres -d gateway_db -c 'SELECT id, chunk_index, embedding IS NOT NULL as has_embedding FROM chunks ORDER BY id DESC LIMIT 5;'" -ForegroundColor White

