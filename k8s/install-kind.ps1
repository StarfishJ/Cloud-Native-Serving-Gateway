# kind 安装脚本

Write-Host "=== 安装 kind ===" -ForegroundColor Green
Write-Host ""

# 检查是否已安装
if (Get-Command kind -ErrorAction SilentlyContinue) {
    Write-Host "kind 已安装" -ForegroundColor Green
    kind version
    exit 0
}

Write-Host "请选择安装方式:" -ForegroundColor Yellow
Write-Host "1. 使用 Chocolatey（需要管理员权限）" -ForegroundColor Cyan
Write-Host "2. 手动下载安装（推荐）" -ForegroundColor Cyan
Write-Host ""

$choice = Read-Host "请输入选项 (1 或 2)"

if ($choice -eq "1") {
    Write-Host "使用 Chocolatey 安装..." -ForegroundColor Yellow
    Write-Host "注意: 需要以管理员身份运行 PowerShell" -ForegroundColor Red
    choco install kind -y
} else {
    Write-Host "手动安装 kind..." -ForegroundColor Yellow
    Write-Host ""
    Write-Host "步骤 1: 下载 kind" -ForegroundColor Cyan
    Write-Host "访问: https://kind.sigs.k8s.io/docs/user/quick-start/#installation" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Windows 安装方法:" -ForegroundColor Cyan
    Write-Host "1. 下载 kind-windows-amd64.exe" -ForegroundColor White
    Write-Host "2. 重命名为 kind.exe" -ForegroundColor White
    Write-Host "3. 放到 PATH 环境变量中的目录（如 C:\Windows\System32）" -ForegroundColor White
    Write-Host ""
    Write-Host "或使用 Go 安装:" -ForegroundColor Cyan
    Write-Host "  go install sigs.k8s.io/kind@latest" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "安装完成后，运行: kind version" -ForegroundColor Green
}


