# Kafka异步处理测试脚本

Write-Host "=== 测试 Kafka 异步处理 ===" -ForegroundColor Green
Write-Host ""

$baseUrl = "http://localhost:8080"

# 测试1: 发送文档索引请求
Write-Host "1. 发送文档索引请求到 /index..." -ForegroundColor Yellow
$testContent = "This is a test document for Kafka async processing. It contains some content that will be processed by the worker service."

$body = @{
    content = $testContent
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/index" -Method POST -Body $body -ContentType "application/json" -UseBasicParsing
    Write-Host "  ✓ 请求成功" -ForegroundColor Green
    Write-Host "  Document ID: $($response.id)" -ForegroundColor Cyan
    Write-Host "  Status: $($response.status)" -ForegroundColor Cyan
    Write-Host "  Message: $($response.message)" -ForegroundColor Cyan
    
    $documentId = $response.id
    Write-Host ""
    
    # 等待几秒让 Worker 处理
    Write-Host "2. 等待 Worker 处理消息（5秒）..." -ForegroundColor Yellow
    Start-Sleep -Seconds 5
    
    # 测试2: 检查文档状态（通过搜索端点间接验证）
    Write-Host "3. 检查文档是否已被处理..." -ForegroundColor Yellow
    Write-Host "   (如果 Worker 正常工作，文档状态应该从 QUEUED 变为 READY)" -ForegroundColor Gray
    Write-Host ""
    
    # 测试3: 发送多个请求测试并发处理
    Write-Host "4. 发送多个文档索引请求测试并发处理..." -ForegroundColor Yellow
    $documents = @()
    for ($i = 1; $i -le 3; $i++) {
        $body = @{
            content = "Test document $i for concurrent processing"
        } | ConvertTo-Json
        
        try {
            $resp = Invoke-RestMethod -Uri "$baseUrl/index" -Method POST -Body $body -ContentType "application/json" -UseBasicParsing
            $documents += $resp.id
            Write-Host "  Document $i : ID=$($resp.id), Status=$($resp.status)" -ForegroundColor Green
        } catch {
            Write-Host "  Document $i : ✗ Failed - $($_.Exception.Message)" -ForegroundColor Red
        }
    }
    
    Write-Host ""
    Write-Host "5. 等待 Worker 处理所有消息（10秒）..." -ForegroundColor Yellow
    Start-Sleep -Seconds 10
    
    Write-Host ""
    Write-Host "=== 验证结果 ===" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "检查方式：" -ForegroundColor Yellow
    Write-Host "1. 查看 Worker 日志: docker-compose logs worker" -ForegroundColor White
    Write-Host "2. 查看 Gateway 日志: docker-compose logs gateway" -ForegroundColor White
    Write-Host "3. 检查数据库中的文档状态（需要连接 PostgreSQL）" -ForegroundColor White
    Write-Host ""
    Write-Host "预期结果：" -ForegroundColor Yellow
    Write-Host "- Worker 日志应该显示 'Processing message' 和 'Successfully processed'" -ForegroundColor White
    Write-Host "- 文档状态应该从 QUEUED → PROCESSING → READY" -ForegroundColor White
    Write-Host "- event_log 表中应该有 PROCESSED 记录" -ForegroundColor White
    
} catch {
    Write-Host "  ✗ 请求失败: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "  响应: $responseBody" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "=== 测试完成 ===" -ForegroundColor Green

