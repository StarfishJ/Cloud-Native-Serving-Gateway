# 使用 Docker 生成 protobuf 代码（无需安装 protoc）

Write-Host "使用 Docker 生成 protobuf 代码..." -ForegroundColor Green

# 检查 Docker 是否运行
try {
    docker ps | Out-Null
} catch {
    Write-Host "错误：Docker 未运行或未安装" -ForegroundColor Red
    exit 1
}

# 使用 protoc Docker 镜像生成代码
Write-Host "正在生成代码..." -ForegroundColor Yellow

# 运行 protoc Docker 容器
docker run --rm `
    -v "${PWD}:/workspace" `
    -w /workspace `
    namely/protoc-all:latest `
    -d api/proto `
    -l go `
    -o api/proto

if ($LASTEXITCODE -eq 0) {
    Write-Host "代码生成成功！" -ForegroundColor Green
    Write-Host "生成的文件在：api/proto/embeddings/" -ForegroundColor Cyan
} else {
    Write-Host "生成失败，尝试替代方案..." -ForegroundColor Yellow
    
    # 替代方案：使用 buf
    Write-Host "使用 buf 生成..." -ForegroundColor Yellow
    docker run --rm `
        -v "${PWD}:/workspace" `
        -w /workspace `
        bufbuild/buf:latest `
        generate api/proto
}

