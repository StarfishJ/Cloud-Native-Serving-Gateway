# Gateway API 测试脚本

Write-Host "=== 测试 Gateway API ===" -ForegroundColor Green
Write-Host ""

# 测试 1: Health Check
Write-Host "1. 测试 /health 端点..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/health" -Method GET
    Write-Host "✓ 成功!" -ForegroundColor Green
    $response | ConvertTo-Json
} catch {
    Write-Host "✗ 失败: $_" -ForegroundColor Red
}

Write-Host ""

# 测试 2: Chat Endpoint
Write-Host "2. 测试 /chat 端点..." -ForegroundColor Yellow
try {
    $body = @{
        message = "你好，这是测试消息"
    } | ConvertTo-Json

    $response = Invoke-RestMethod -Uri "http://localhost:8080/chat" -Method POST -Body $body -ContentType "application/json"
    Write-Host "✓ 成功!" -ForegroundColor Green
    $response | ConvertTo-Json
} catch {
    Write-Host "✗ 失败: $_" -ForegroundColor Red
}

Write-Host ""
Write-Host "=== 测试完成 ===" -ForegroundColor Green

