# 生成 protobuf 代码指南

## 前置要求

1. 安装 protoc 编译器（已安装 ✅）
2. 已安装 Go protobuf 插件（已安装 ✅）

## 生成命令

**在项目根目录运行**：

```powershell
# 方法 1：使用项目根目录（推荐）
cd "D:\Cloud-Native Serving Gateway"
$env:PATH += ";C:\Users\james\tools\protoc\bin"
protoc --go_out=. --go-grpc_out=. --proto_path=. api/proto/embeddings.proto

# 生成后，文件会被放到正确的位置：api/proto/embeddings/
```

## 为什么会有嵌套目录问题？

### 问题原因

protoc 根据 `go_package` 选项生成目录结构：

```protobuf
option go_package = "cloud-native-serving-gateway/api/proto/embeddings";
```

protoc 会：
1. 创建 `cloud-native-serving-gateway/api/proto/embeddings/` 目录
2. 因为我们的模块名也是 `cloud-native-serving-gateway`，所以看起来有嵌套

### 解决方案

生成代码后，需要**手动移动**文件到正确位置：

```powershell
# 移动生成的文件到正确位置
Move-Item -Path "cloud-native-serving-gateway\api\proto\embeddings\*" -Destination "api\proto\embeddings\" -Force

# 删除空的 cloud-native-serving-gateway 目录
Remove-Item -Path "cloud-native-serving-gateway" -Recurse -Force
```

或者使用 `--go_out` 和 `--go-grpc_out` 的路径选项（需要测试）。

## 生成的文件

会在 `api/proto/embeddings/` 目录下生成：

1. `embeddings.pb.go` - 消息类型
   - `EmbeddingRequest` 结构体
   - `EmbeddingResponse` 结构体

2. `embeddings_grpc.pb.go` - 服务接口
   - `EmbeddingsServiceServer` 接口（需要实现）
   - `EmbeddingsServiceClient` 客户端（用于调用）

## 验证

生成后，检查文件是否存在：

```powershell
ls api/proto/embeddings/
```

应该看到两个 `.go` 文件。

## 如果遇到错误

1. **protoc 未找到**：确保 protoc 在 PATH 中（`$env:PATH += ";C:\Users\james\tools\protoc\bin"`）
2. **插件未安装**：运行 `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`
3. **路径错误**：确保在项目根目录运行命令

## 自动化脚本（可选）

可以创建一个脚本来自动处理：

```powershell
# generate_proto.ps1
$env:PATH += ";C:\Users\james\tools\protoc\bin"
protoc --go_out=. --go-grpc_out=. --proto_path=. api/proto/embeddings.proto

# 移动文件
if (Test-Path "cloud-native-serving-gateway\api\proto\embeddings") {
    Move-Item -Path "cloud-native-serving-gateway\api\proto\embeddings\*" -Destination "api\proto\embeddings\" -Force
    Remove-Item -Path "cloud-native-serving-gateway" -Recurse -Force
    Write-Host "文件已移动到正确位置"
}
```
