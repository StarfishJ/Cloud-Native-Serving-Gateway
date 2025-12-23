# 手动安装 protoc（无需管理员权限）

## 问题

Chocolatey 安装需要管理员权限，如果无法获取权限，可以手动安装。

## 手动安装步骤

### 1. 下载 protoc

访问：https://github.com/protocolbuffers/protobuf/releases

找到最新的 Windows 版本，下载：
- `protoc-xx.x-win64.zip`（64位系统）

### 2. 解压

解压到一个你**有权限**的目录，例如：
- `C:\Users\你的用户名\tools\protoc`
- `D:\tools\protoc`

### 3. 添加到 PATH（临时）

在 PowerShell 中运行（每次打开新终端需要重新设置）：

```powershell
$env:PATH += ";C:\Users\你的用户名\tools\protoc\bin"
```

### 4. 验证

```powershell
protoc --version
```

应该显示版本号。

### 5. 永久添加到 PATH（可选）

如果想永久添加：

1. 右键"此电脑" → 属性
2. 高级系统设置
3. 环境变量
4. 用户变量 → Path → 编辑
5. 添加：`C:\Users\你的用户名\tools\protoc\bin`

---

**或者**，我们可以先手动创建代码结构，让 protoc 在 Docker 容器中运行。

