# Embeddings Service (gRPC 服务)

## 功能说明

这是一个 gRPC 服务，用于生成文本的嵌入向量（embeddings）。

## 启动方式

```bash
# 使用默认端口 50051
go run cmd/embeddings/main.go

# 或指定端口
EMBEDDINGS_PORT=50051 go run cmd/embeddings/main.go
```

## 接口说明

### GenerateEmbedding

**输入**：文本内容  
**输出**：嵌入向量（float32 数组）和维度

**示例调用**（使用 grpcurl 工具）：

```bash
# 安装 grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# 调用服务
grpcurl -plaintext -d '{"text": "Hello world"}' localhost:50051 embeddings.EmbeddingsService/GenerateEmbedding
```

## 当前实现

目前使用**模拟数据**生成向量，主要用于演示。

**后续改进**：
- 集成真实的嵌入模型（OpenAI、本地模型等）
- 添加缓存机制
- 添加监控指标
- 支持批量处理

