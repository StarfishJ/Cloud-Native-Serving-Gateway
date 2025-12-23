# 生成 protobuf 代码的脚本

Write-Host "正在生成 protobuf 代码..." -ForegroundColor Green

# 添加 protoc 到 PATH
$env:PATH += ";C:\Users\james\tools\protoc\bin"

# 检查 protoc 是否可用
try {
    $version = protoc --version 2>&1
    Write-Host "protoc 版本: $version" -ForegroundColor Cyan
} catch {
    Write-Host "错误: protoc 未找到，请确保已安装并添加到 PATH" -ForegroundColor Red
    exit 1
}

# 在项目根目录运行
$rootDir = Split-Path -Parent $PSScriptRoot
Push-Location $rootDir

try {
    # 生成代码
    Write-Host "生成代码..." -ForegroundColor Yellow
    protoc --go_out=. --go-grpc_out=. --proto_path=. api/proto/embeddings.proto

    # 移动文件到正确位置（如果生成了嵌套目录）
    if (Test-Path "cloud-native-serving-gateway\api\proto\embeddings") {
        Write-Host "移动文件到正确位置..." -ForegroundColor Yellow
        Move-Item -Path "cloud-native-serving-gateway\api\proto\embeddings\*" -Destination "api\proto\embeddings\" -Force
        Remove-Item -Path "cloud-native-serving-gateway" -Recurse -Force
        Write-Host "文件已移动到 api/proto/embeddings/" -ForegroundColor Green
    }

    # 验证文件
    if (Test-Path "api\proto\embeddings\embeddings.pb.go") {
        Write-Host "✅ 代码生成成功！" -ForegroundColor Green
        Write-Host "生成的文件：" -ForegroundColor Cyan
        Get-ChildItem -Path "api\proto\embeddings" -Filter "*.go" | ForEach-Object {
            Write-Host "  - $($_.Name)" -ForegroundColor White
        }
    } else {
        Write-Host "⚠️  警告：未找到生成的文件" -ForegroundColor Yellow
    }

} catch {
    Write-Host "错误: $_" -ForegroundColor Red
    exit 1
} finally {
    Pop-Location
}

