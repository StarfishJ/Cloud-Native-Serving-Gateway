# 本地启动服务脚本（不依赖 Docker Compose）

Write-Host "=== 本地服务启动脚本 ===" -ForegroundColor Green
Write-Host ""

# 检查 Docker 是否可用（用于启动 PostgreSQL 和 Redis）
$dockerAvailable = $false
try {
    docker version 2>&1 | Out-Null
    $dockerAvailable = $true
    Write-Host "✅ Docker 可用" -ForegroundColor Green
} catch {
    Write-Host "⚠️  Docker 不可用，将跳过数据库服务启动" -ForegroundColor Yellow
}

Write-Host ""

# 1. 启动 PostgreSQL（如果 Docker 可用）
if ($dockerAvailable) {
    Write-Host "1. 检查 PostgreSQL..." -ForegroundColor Cyan
    $postgresRunning = docker ps --filter "name=postgres" --format "{{.Names}}" 2>&1
    if ($postgresRunning -match "postgres") {
        Write-Host "   ✅ PostgreSQL 已在运行" -ForegroundColor Green
    } else {
        Write-Host "   启动 PostgreSQL..." -ForegroundColor Yellow
        docker run -d --name postgres `
            -e POSTGRES_PASSWORD=postgres `
            -e POSTGRES_DB=gateway_db `
            -p 5432:5432 `
            postgres:15 2>&1 | Out-Null
        if ($LASTEXITCODE -eq 0) {
            Write-Host "   ✅ PostgreSQL 已启动" -ForegroundColor Green
            Start-Sleep -Seconds 3
        } else {
            Write-Host "   ⚠️  PostgreSQL 启动失败（可能已存在）" -ForegroundColor Yellow
        }
    }
} else {
    Write-Host "1. ⚠️  跳过 PostgreSQL（Docker 不可用）" -ForegroundColor Yellow
    Write-Host "   请确保 PostgreSQL 在 localhost:5432 运行" -ForegroundColor White
}

Write-Host ""

# 2. 启动 Redis（如果 Docker 可用）
if ($dockerAvailable) {
    Write-Host "2. 检查 Redis..." -ForegroundColor Cyan
    $redisRunning = docker ps --filter "name=redis" --format "{{.Names}}" 2>&1
    if ($redisRunning -match "redis") {
        Write-Host "   ✅ Redis 已在运行" -ForegroundColor Green
    } else {
        Write-Host "   启动 Redis..." -ForegroundColor Yellow
        docker run -d --name redis `
            -p 6379:6379 `
            redis:7 redis-server --requirepass redis 2>&1 | Out-Null
        if ($LASTEXITCODE -eq 0) {
            Write-Host "   ✅ Redis 已启动" -ForegroundColor Green
        } else {
            Write-Host "   ⚠️  Redis 启动失败（可能已存在）" -ForegroundColor Yellow
        }
    }
} else {
    Write-Host "2. ⚠️  跳过 Redis（Docker 不可用）" -ForegroundColor Yellow
    Write-Host "   请确保 Redis 在 localhost:6379 运行" -ForegroundColor White
}

Write-Host ""

# 3. 检查编译文件
Write-Host "3. 检查编译文件..." -ForegroundColor Cyan
if (Test-Path "embeddings.exe") {
    Write-Host "   ✅ embeddings.exe 存在" -ForegroundColor Green
} else {
    Write-Host "   ⚠️  embeddings.exe 不存在，正在编译..." -ForegroundColor Yellow
    go build -o embeddings.exe ./cmd/embeddings
    if ($LASTEXITCODE -eq 0) {
        Write-Host "   ✅ 编译成功" -ForegroundColor Green
    } else {
        Write-Host "   ❌ 编译失败" -ForegroundColor Red
        exit 1
    }
}

if (Test-Path "worker.exe") {
    Write-Host "   ✅ worker.exe 存在" -ForegroundColor Green
} else {
    Write-Host "   ⚠️  worker.exe 不存在，正在编译..." -ForegroundColor Yellow
    go build -o worker.exe ./cmd/worker
    if ($LASTEXITCODE -eq 0) {
        Write-Host "   ✅ 编译成功" -ForegroundColor Green
    } else {
        Write-Host "   ❌ 编译失败" -ForegroundColor Red
        exit 1
    }
}

Write-Host ""

# 4. 启动说明
Write-Host "4. 启动服务说明..." -ForegroundColor Cyan
Write-Host ""
Write-Host "   请按以下顺序在**不同的终端**中启动服务：" -ForegroundColor Yellow
Write-Host ""
Write-Host "   终端 1 - Embeddings gRPC 服务：" -ForegroundColor White
Write-Host "     `$env:EMBEDDINGS_PORT='50051'" -ForegroundColor Cyan
Write-Host "     .\embeddings.exe" -ForegroundColor Cyan
Write-Host ""
Write-Host "   终端 2 - Worker：" -ForegroundColor White
Write-Host "     `$env:EMBEDDINGS_ADDRESS='localhost:50051'" -ForegroundColor Cyan
Write-Host "     `$env:POSTGRES_HOST='localhost'" -ForegroundColor Cyan
Write-Host "     `$env:POSTGRES_PORT='5432'" -ForegroundColor Cyan
Write-Host "     `$env:POSTGRES_USER='postgres'" -ForegroundColor Cyan
Write-Host "     `$env:POSTGRES_PASSWORD='postgres'" -ForegroundColor Cyan
Write-Host "     `$env:POSTGRES_DB='gateway_db'" -ForegroundColor Cyan
Write-Host "     `$env:KAFKA_BROKERS='localhost:9092'" -ForegroundColor Cyan
Write-Host "     `$env:KAFKA_TOPIC='document-index'" -ForegroundColor Cyan
Write-Host "     .\worker.exe" -ForegroundColor Cyan
Write-Host ""
Write-Host "   终端 3 - Gateway（可选）：" -ForegroundColor White
Write-Host "     .\gateway.exe" -ForegroundColor Cyan
Write-Host ""

# 5. 快速测试命令
Write-Host "5. 测试 gRPC 服务（可选）：" -ForegroundColor Cyan
Write-Host ""
Write-Host "   安装 grpcurl：" -ForegroundColor White
Write-Host "     go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest" -ForegroundColor Cyan
Write-Host ""
Write-Host "   测试调用：" -ForegroundColor White
Write-Host "     grpcurl -plaintext -d '{\"text\": \"Hello world\"}' localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding" -ForegroundColor Cyan
Write-Host ""

Write-Host "=== 准备完成 ===" -ForegroundColor Green
Write-Host ""
Write-Host "提示：" -ForegroundColor Cyan
Write-Host "  - 确保 Embeddings 服务先启动，Worker 才能连接" -ForegroundColor White
Write-Host "  - Kafka 需要单独启动（如果使用完整流程）" -ForegroundColor White
Write-Host "  - 查看日志确认服务正常运行" -ForegroundColor White

