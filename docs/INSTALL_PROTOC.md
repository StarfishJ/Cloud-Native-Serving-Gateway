# 安装 protoc 编译器

## Windows 安装方法

### 方法 1: 使用 Chocolatey（推荐）

```powershell
# 以管理员身份运行 PowerShell
choco install protoc
```

### 方法 2: 手动下载

1. 访问：https://github.com/protocolbuffers/protobuf/releases
2. 下载：`protoc-xx.x-win64.zip`
3. 解压到：`C:\Program Files\protoc`
4. 添加到 PATH 环境变量

### 方法 3: 使用 Go 工具（临时方案）

如果暂时不想安装 protoc，我们可以先手动创建代码结构，稍后再生成。

## 验证安装

```powershell
protoc --version
```

应该显示版本号，如：`libprotoc 3.xx.x`


