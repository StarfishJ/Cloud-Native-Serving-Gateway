# 本地测试 gRPC 集成（不依赖 Docker）

Write-Host "=== 本地测试 gRPC 集成 ===" -ForegroundColor Green
Write-Host ""

# 检查 Go 是否安装
Write-Host "1. 检查环境..." -ForegroundColor Cyan
try {
    $goVersion = go version
    Write-Host "  ✅ Go: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "  ❌ Go 未安装" -ForegroundColor Red
    exit 1
}

# 检查 protoc
try {
    $env:PATH += ";C:\Users\james\tools\protoc\bin"
    $protocVersion = protoc --version 2>&1
    Write-Host "  ✅ protoc: $protocVersion" -ForegroundColor Green
} catch {
    Write-Host "  ⚠️  protoc 未找到，但可以继续测试（如果代码已生成）" -ForegroundColor Yellow
}

Write-Host ""

# 2. 编译服务
Write-Host "2. 编译服务..." -ForegroundColor Cyan

Write-Host "  编译 Embeddings 服务..." -ForegroundColor Yellow
go build -o embeddings.exe ./cmd/embeddings
if ($LASTEXITCODE -eq 0) {
    Write-Host "  ✅ Embeddings 服务编译成功" -ForegroundColor Green
} else {
    Write-Host "  ❌ Embeddings 服务编译失败" -ForegroundColor Red
    exit 1
}

Write-Host "  编译 Worker..." -ForegroundColor Yellow
go build -o worker.exe ./cmd/worker
if ($LASTEXITCODE -eq 0) {
    Write-Host "  ✅ Worker 编译成功" -ForegroundColor Green
} else {
    Write-Host "  ❌ Worker 编译失败" -ForegroundColor Red
    exit 1
}

Write-Host ""

# 3. 启动服务说明
Write-Host "3. 启动服务说明..." -ForegroundColor Cyan
Write-Host ""
Write-Host "  需要启动以下服务（按顺序）：" -ForegroundColor Yellow
Write-Host ""
Write-Host "  终端 1 - PostgreSQL（如果未运行）：" -ForegroundColor White
Write-Host "    docker run -d --name postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=gateway_db -p 5432:5432 postgres:15" -ForegroundColor Gray
Write-Host ""
Write-Host "  终端 2 - Redis（如果未运行）：" -ForegroundColor White
Write-Host "    docker run -d --name redis -p 6379:6379 redis:7 redis-server --requirepass redis" -ForegroundColor Gray
Write-Host ""
Write-Host "  终端 3 - Embeddings gRPC 服务：" -ForegroundColor White
Write-Host "    .\embeddings.exe" -ForegroundColor Cyan
Write-Host "    或设置端口: `$env:EMBEDDINGS_PORT='50051'; .\embeddings.exe" -ForegroundColor Cyan
Write-Host ""
Write-Host "  终端 4 - Worker：" -ForegroundColor White
Write-Host "    `$env:EMBEDDINGS_ADDRESS='localhost:50051'" -ForegroundColor Cyan
Write-Host "    `$env:POSTGRES_HOST='localhost'" -ForegroundColor Cyan
Write-Host "    `$env:KAFKA_BROKERS='localhost:9092'" -ForegroundColor Cyan
Write-Host "    .\worker.exe" -ForegroundColor Cyan
Write-Host ""
Write-Host "  终端 5 - Gateway（如果未运行）：" -ForegroundColor White
Write-Host "    .\gateway.exe" -ForegroundColor Cyan
Write-Host ""

# 4. 测试连接
Write-Host "4. 测试 gRPC 服务连接..." -ForegroundColor Cyan
Write-Host "   等待 3 秒后测试..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

# 检查端口是否监听
$port50051 = Get-NetTCPConnection -LocalPort 50051 -ErrorAction SilentlyContinue
if ($port50051) {
    Write-Host "  ✅ 端口 50051 正在监听" -ForegroundColor Green
    Write-Host "     连接信息: $($port50051 | Select-Object -First 1 | Format-List | Out-String)" -ForegroundColor White
} else {
    Write-Host "  ⚠️  端口 50051 未监听，请先启动 Embeddings 服务" -ForegroundColor Yellow
}

Write-Host ""

# 5. 使用 grpcurl 测试（如果可用）
Write-Host "5. 测试 gRPC 调用（需要 grpcurl）..." -ForegroundColor Cyan
try {
    $grpcurl = Get-Command grpcurl -ErrorAction SilentlyContinue
    if ($grpcurl) {
        Write-Host "  ✅ grpcurl 已安装" -ForegroundColor Green
        Write-Host "     测试命令:" -ForegroundColor White
        Write-Host "     grpcurl -plaintext -d '{\"text\": \"Hello world\"}' localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding" -ForegroundColor Cyan
    } else {
        Write-Host "  ⚠️  grpcurl 未安装" -ForegroundColor Yellow
        Write-Host "     安装命令: go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest" -ForegroundColor Cyan
    }
} catch {
    Write-Host "  ⚠️  grpcurl 未安装" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=== 测试说明完成 ===" -ForegroundColor Green
Write-Host ""
Write-Host "提示：" -ForegroundColor Cyan
Write-Host "  - 本地测试需要手动启动各个服务" -ForegroundColor White
Write-Host "  - 确保数据库和 Redis 已运行" -ForegroundColor White
Write-Host "  - Embeddings 服务必须先启动，Worker 才能连接" -ForegroundColor White
Write-Host "  - 查看日志确认服务正常运行" -ForegroundColor White

