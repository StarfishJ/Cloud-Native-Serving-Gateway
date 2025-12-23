# gRPC 服务实现 - 分步教程

## 📚 第一步：理解 protobuf（已完成）

我们已经创建了 `api/proto/embeddings.proto` 文件。

### 这个文件的作用

就像定义函数签名一样：

```go
// 普通函数
func GenerateEmbedding(text string) ([]float32, error)

// gRPC 服务（通过 protobuf 定义）
rpc GenerateEmbedding(EmbeddingRequest) returns (EmbeddingResponse)
```

### 关键概念

1. **service** = 接口定义
2. **message** = 数据结构（请求/响应）
3. **rpc** = 方法定义

## 📝 第二步：生成 Go 代码（需要 protoc）

### 安装 protoc

**方法 1：管理员权限安装**
```powershell
# 以管理员身份运行 PowerShell
choco install protoc -y
```

**方法 2：手动下载**
1. 访问：https://github.com/protocolbuffers/protobuf/releases
2. 下载：`protoc-xx.x-win64.zip`
3. 解压到：`C:\Program Files\protoc`
4. 添加到 PATH

### 生成代码

安装 protoc 后，运行：

```powershell
protoc --go_out=. --go-grpc_out=. api/proto/embeddings.proto
```

这会生成：
- `api/proto/embeddings/embeddings.pb.go` - 消息类型
- `api/proto/embeddings/embeddings_grpc.pb.go` - 服务接口

## 🔧 第三步：实现服务端

创建一个新的服务：`cmd/embeddings/main.go`

实现 `EmbeddingsService` 接口。

## 📞 第四步：实现客户端

在 Worker 中调用 gRPC 服务。

## 🐳 第五步：添加到 Docker Compose

部署 Embeddings 服务。

---

**当前状态**：第一步完成 ✅

**下一步**：安装 protoc 后，我们可以继续生成代码。


