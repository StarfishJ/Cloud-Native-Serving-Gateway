# 简化方案：使用在线工具或手动创建

Write-Host "生成 protobuf 代码的几种方法：" -ForegroundColor Green
Write-Host ""

Write-Host "方法 1：使用 Docker（推荐）" -ForegroundColor Cyan
Write-Host "  .\scripts\generate_protobuf_docker.ps1" -ForegroundColor White
Write-Host ""

Write-Host "方法 2：手动下载 protoc" -ForegroundColor Cyan
Write-Host "  1. 访问：https://github.com/protocolbuffers/protobuf/releases" -ForegroundColor White
Write-Host "  2. 下载：protoc-27.1-win64.zip（或最新版本）" -ForegroundColor White
Write-Host "  3. 解压到：$env:USERPROFILE\tools\protoc" -ForegroundColor White
Write-Host "  4. 运行：`$env:PATH += `";$env:USERPROFILE\tools\protoc\bin`"" -ForegroundColor White
Write-Host "  5. 运行：protoc --go_out=. --go-grpc_out=. api/proto/embeddings.proto" -ForegroundColor White
Write-Host ""

Write-Host "方法 3：使用用户级安装脚本" -ForegroundColor Cyan
Write-Host "  .\scripts\install_protoc_user.ps1" -ForegroundColor White
Write-Host ""

Write-Host "选择哪种方法？" -ForegroundColor Yellow

