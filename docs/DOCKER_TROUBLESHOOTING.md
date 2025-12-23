# Docker 连接问题排查

## 错误信息

```
error during connect: Get "http://%2F%2F.%2Fpipe%2FdockerDesktopLinuxEngine/v1.47/containers/json?all=1": 
open //./pipe/dockerDesktopLinuxEngine: The system cannot find the file specified.
```

## 原因

这个错误表示：
- Docker Desktop 没有运行
- Docker daemon 无法连接
- Docker Desktop 服务未正确启动

## 解决方案

### 方案 1: 启动 Docker Desktop

1. **打开 Docker Desktop**
   - 在 Windows 开始菜单搜索 "Docker Desktop"
   - 点击启动

2. **等待 Docker Desktop 完全启动**
   - 等待系统托盘图标显示 "Docker Desktop is running"
   - 通常需要 30-60 秒

3. **验证 Docker 是否运行**
   ```powershell
   docker version
   ```
   应该看到客户端和服务端版本信息

### 方案 2: 重启 Docker Desktop

如果 Docker Desktop 已运行但仍无法连接：

1. **右键点击系统托盘的 Docker 图标**
2. **选择 "Restart Docker Desktop"**
3. **等待重启完成**

### 方案 3: 检查 Docker 服务

```powershell
# 检查 Docker 服务状态
Get-Service -Name "*docker*"

# 如果服务未运行，尝试启动
Start-Service -Name "com.docker.service"
```

### 方案 4: 使用本地测试（不依赖 Docker）

如果 Docker 无法使用，可以在本地直接运行服务进行测试。

