# Protobuf 定义文件说明

## 什么是 protobuf？

**Protocol Buffers (protobuf)** 是 Google 开发的一种数据序列化格式，类似于 JSON，但：
- 更小（二进制格式）
- 更快（解析速度快）
- 类型安全（强类型定义）

## 文件说明

### `embeddings.proto`

这个文件定义了我们的 gRPC 服务接口：

1. **service EmbeddingsService**
   - 定义服务名称
   - 包含方法：`GenerateEmbedding`

2. **message EmbeddingRequest**
   - 请求参数
   - `text`: 要生成向量的文本

3. **message EmbeddingResponse**
   - 响应结果
   - `embedding`: 生成的向量数组
   - `dimension`: 向量维度

## 生成 Go 代码

安装 protoc 编译器后，运行：

```bash
protoc --go_out=. --go-grpc_out=. api/proto/embeddings.proto
```

这会生成：
- `embeddings.pb.go` - 消息类型
- `embeddings_grpc.pb.go` - 服务接口

## 下一步

1. 安装 protoc 编译器
2. 生成 Go 代码
3. 实现服务端
4. 实现客户端

