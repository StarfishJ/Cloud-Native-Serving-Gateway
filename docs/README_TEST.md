# Gateway 测试指南

## 服务器已启动 ✓

从终端输出可以看到服务器已经成功运行在 `http://localhost:8080`

## 测试方法

### 方法 1: 使用 PowerShell 脚本（推荐）

在**新的 PowerShell 窗口**中运行：

```powershell
.\test.ps1
```

### 方法 2: 使用浏览器

1. **测试健康检查端点**：
   - 打开浏览器访问：`http://localhost:8080/health`
   - 应该看到：`{"status":"healthy","service":"gateway"}`

2. **测试聊天端点**：
   - 需要使用浏览器插件（如 Postman、REST Client）或开发者工具
   - 或者使用下面的 curl 命令

### 方法 3: 使用 curl（如果已安装）

在新的终端窗口运行：

```bash
# 测试健康检查
curl http://localhost:8080/health

# 测试聊天接口
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d "{\"message\":\"你好\"}"
```

### 方法 4: 使用 Postman 或类似工具

1. **GET /health**
   - URL: `http://localhost:8080/health`
   - Method: GET

2. **POST /chat**
   - URL: `http://localhost:8080/chat`
   - Method: POST
   - Headers: `Content-Type: application/json`
   - Body (JSON):
     ```json
     {
       "message": "你好"
     }
     ```

## 预期结果

### /health 响应
```json
{
  "status": "healthy",
  "service": "gateway"
}
```

### /chat 响应
```json
{
  "response": "这是一个Mock响应。您说: 你好"
}
```

## 注意事项

- 确保服务器正在运行（终端显示 `Listening and serving HTTP on :8080`）
- 如果看到 404 错误，检查 URL 路径是否正确
- 如果服务器未启动，运行：`go run ./cmd/gateway/main.go`

