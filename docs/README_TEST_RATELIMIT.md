# 限流功能测试指南

## 测试方法

### 方法 1: 使用 PowerShell 脚本（推荐）

```powershell
.\test_ratelimit.ps1
```

### 方法 2: 手动测试

#### 测试正常请求

```powershell
# 设置 API Key
$headers = @{
    "X-API-Key" = "test-key-123"
}

# 发送请求
Invoke-RestMethod -Uri "http://localhost:8080/search?query=test" -Method GET -Headers $headers
```

#### 测试限流（快速发送大量请求）

```powershell
$headers = @{
    "X-API-Key" = "test-key-123"
}

# 快速发送 105 个请求
for ($i = 1; $i -le 105; $i++) {
    try {
        Invoke-WebRequest -Uri "http://localhost:8080/search?query=test" -Method GET -Headers $headers
        Write-Host "请求 $i : 成功"
    } catch {
        if ($_.Exception.Response.StatusCode -eq 429) {
            Write-Host "请求 $i : 被限流 (HTTP 429)"
            $retryAfter = $_.Exception.Response.Headers.'Retry-After'
            Write-Host "Retry-After: $retryAfter 秒"
            break
        }
    }
}
```

### 方法 3: 使用 curl（如果已安装）

```bash
# 正常请求
curl -H "X-API-Key: test-key-123" http://localhost:8080/search?query=test

# 快速发送多个请求测试限流
for i in {1..105}; do
    curl -H "X-API-Key: test-key-123" http://localhost:8080/search?query=test
    echo "Request $i"
done
```

### 方法 4: 使用 Postman 或类似工具

1. 创建新请求
2. URL: `http://localhost:8080/search?query=test`
3. Method: GET
4. Headers:
   - `X-API-Key: test-key-123`
5. 使用 Postman 的 Runner 功能快速发送多个请求

## 预期结果

### 正常请求（200 OK）

响应头：
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 99
X-RateLimit-Window: 1m0s
```

响应体：
```json
{
  "results": [...],
  "total": 0,
  "page": 1,
  "page_size": 10
}
```

### 超过限流（429 Too Many Requests）

响应头：
```
Retry-After: 30
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 0
X-RateLimit-Window: 1m0s
```

响应体：
```json
{
  "error": "Rate limit exceeded",
  "retry_after": 30,
  "limit": 100,
  "window": "1m0s"
}
```

## 测试场景

### 场景 1: 正常使用
- 发送 10 个请求
- 预期：全部成功，剩余 token 递减

### 场景 2: 突发流量
- 快速发送 100 个请求（在 1 秒内）
- 预期：前 100 个成功（Burst Size），后续被限流

### 场景 3: 持续请求
- 每秒发送 2 个请求，持续 1 分钟
- 预期：前 60 秒内成功（100 请求/分钟限制），之后被限流

### 场景 4: 不同 API Key
- 使用不同的 API Key 发送请求
- 预期：每个 API Key 有独立的限流计数

## 注意事项

1. **确保服务正在运行**
   ```powershell
   # 检查服务是否运行
   Invoke-RestMethod -Uri "http://localhost:8080/health"
   ```

2. **确保 Redis 正在运行**
   - 如果使用 Docker Compose，检查 Redis 容器状态
   - 如果 Redis 未运行，限流会降级为允许所有请求

3. **Token Bucket 特性**
   - 允许突发流量（Burst Size = 100）
   - Token 会持续补充（100 token/分钟）
   - 如果快速发送 100 个请求，会立即消耗所有 token
   - 之后需要等待 token 补充才能继续请求

4. **测试不同端点**
   - `/search` - 应该被限流
   - `/index` - 应该被限流
   - `/chat` - 应该被限流
   - `/health` - **不应该**被限流

## 调试技巧

如果限流不工作，检查：

1. **Redis 连接**
   ```powershell
   # 检查健康检查端点
   Invoke-RestMethod -Uri "http://localhost:8080/health"
   # 应该显示 "redis": "healthy"
   ```

2. **查看日志**
   - Gateway 容器的日志应该显示 Redis 连接成功
   - 如果有错误，会显示在日志中

3. **检查 Redis 中的数据**
   ```bash
   # 进入 Redis 容器
   docker exec -it <redis-container-name> redis-cli -a redis
   
   # 查看限流 key
   KEYS ratelimit:token:*
   
   # 查看具体 key 的值
   HGETALL ratelimit:token:test-key-123
   ```

