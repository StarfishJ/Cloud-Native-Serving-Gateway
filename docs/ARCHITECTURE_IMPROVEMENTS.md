# 文件架构改进建议

## 🔍 当前问题分析

### 1. 可执行文件在根目录
- `gateway.exe`, `worker.exe`, `embeddings.exe` 不应该提交到仓库
- 应该被 `.gitignore` 忽略

### 2. 测试文件分散
- `test_*.ps1` 和 `test_grpc_client.go` 都在根目录
- 应该组织到 `tests/` 目录

### 3. 脚本文件不统一
- `scripts/` 目录有部分脚本
- `start_local_services.ps1` 在根目录
- 应该统一管理

### 4. 配置文件组织
- `prometheus/` 和 `grafana/` 可以合并到 `deployments/` 或 `config/`
- 更符合"部署配置"的概念

### 5. 空目录或冗余目录
- `k8s/api/proto/` 看起来是空的或冗余的

### 6. 文档命名不统一
- `docs/` 目录有中文文件名（如 `00_环境准备.md`）
- 建议统一为英文命名

---

## ✅ 改进方案

### 方案 1：推荐结构（更专业）

```
Cloud-Native Serving Gateway/
├── cmd/                    # 应用程序入口点
│   ├── gateway/
│   ├── worker/
│   └── embeddings/
│
├── internal/                # 内部包
│   ├── config/
│   ├── database/
│   ├── handler/
│   ├── middleware/
│   ├── models/
│   └── ...
│
├── api/                     # API 定义
│   └── proto/
│
├── deployments/              # 部署配置（新）
│   ├── docker/              # Docker 相关
│   │   ├── docker-compose.yml
│   │   ├── Dockerfile
│   │   ├── Dockerfile.worker
│   │   └── Dockerfile.embeddings
│   ├── kubernetes/          # K8s 配置（从 k8s/ 移动）
│   │   ├── *.yaml
│   │   └── scripts/
│   ├── monitoring/          # 监控配置（新）
│   │   ├── prometheus/
│   │   └── grafana/
│   └── scripts/             # 部署脚本
│       └── start_local_services.ps1
│
├── tests/                   # 测试文件（新）
│   ├── integration/        # 集成测试
│   │   ├── test_grpc_client.go
│   │   ├── test_grpc.ps1
│   │   ├── test_kafka.ps1
│   │   └── test_ratelimit.ps1
│   ├── load/               # 负载测试
│   │   └── k6_index_test.js
│   └── unit/               # 单元测试（未来）
│
├── scripts/                 # 开发工具脚本
│   ├── generate_proto.ps1
│   └── ...
│
├── docs/                    # 文档
│   ├── architecture/        # 架构文档
│   ├── deployment/          # 部署文档
│   ├── development/        # 开发文档
│   └── ...
│
├── .gitignore              # Git 忽略文件
├── go.mod
├── go.sum
└── README.md
```

### 方案 2：保守改进（最小改动）

保持现有结构，只做必要调整：

```
Cloud-Native Serving Gateway/
├── cmd/
├── internal/
├── api/
├── k8s/                    # 保持原样
├── prometheus/             # 保持原样
├── grafana/                # 保持原样
│
├── tests/                  # 新建：移动所有测试文件
│   ├── test_grpc_client.go
│   ├── test_grpc.ps1
│   ├── test_grpc_local.ps1
│   ├── test_kafka.ps1
│   ├── test_ratelimit.ps1
│   ├── test.ps1
│   └── k6_index_test.js
│
├── scripts/                # 统一脚本目录
│   ├── generate_proto.ps1
│   ├── generate_protobuf_*.ps1
│   └── start_local_services.ps1  # 从根目录移动
│
├── docs/                   # 文档（已整理）
│
├── docker-compose.yml      # 保持在根目录（方便使用）
├── Dockerfile*            # 保持在根目录（Docker 约定）
├── .gitignore             # 更新：忽略 .exe 文件
├── go.mod
├── go.sum
└── README.md
```

---

## 🎯 具体改进步骤

### 1. 更新 .gitignore

```gitignore
# Binaries
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output of the go coverage tool
*.out

# Dependency directories
vendor/

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Build artifacts
bin/
dist/
```

### 2. 创建 tests/ 目录并移动测试文件

```powershell
# 创建目录
New-Item -ItemType Directory -Path "tests"
New-Item -ItemType Directory -Path "tests/integration"
New-Item -ItemType Directory -Path "tests/load"

# 移动测试文件
Move-Item -Path "test_*.ps1" -Destination "tests/integration/"
Move-Item -Path "test_grpc_client.go" -Destination "tests/integration/"
Move-Item -Path "k6_index_test.js" -Destination "tests/load/"
```

### 3. 移动脚本文件

```powershell
Move-Item -Path "start_local_services.ps1" -Destination "scripts/"
```

### 4. 清理空目录

```powershell
# 检查并删除 k8s/api/proto/（如果是空的）
Remove-Item -Path "k8s/api" -Recurse -Force -ErrorAction SilentlyContinue
```

### 5. 统一文档命名（可选）

```powershell
# 重命名中文文档为英文
Rename-Item -Path "docs/00_环境准备.md" -NewName "docs/00_SETUP.md"
Rename-Item -Path "docs/README_开始之前.md" -NewName "docs/README_BEFORE_START.md"
```

---

## 📊 改进对比

| 方面 | 当前 | 改进后 |
|------|------|--------|
| **测试文件** | 分散在根目录 | 统一在 `tests/` |
| **脚本文件** | 部分在根目录 | 统一在 `scripts/` |
| **可执行文件** | 在根目录（应忽略） | 被 `.gitignore` 忽略 |
| **配置文件** | 分散 | 可考虑合并到 `deployments/` |
| **文档组织** | 有中文文件名 | 统一英文命名（可选） |

---

## 🚀 推荐实施顺序

### 优先级 1（必须做）
1. ✅ 更新 `.gitignore` 忽略 `.exe` 文件
2. ✅ 创建 `tests/` 目录，移动测试文件
3. ✅ 移动 `start_local_services.ps1` 到 `scripts/`

### 优先级 2（建议做）
4. ⚠️ 清理空目录 `k8s/api/proto/`
5. ⚠️ 统一文档命名（中文 → 英文）

### 优先级 3（可选）
6. 💡 考虑将 `prometheus/` 和 `grafana/` 合并到 `deployments/monitoring/`
7. 💡 考虑将 `k8s/` 重命名为 `deployments/kubernetes/`

---

## 💡 额外建议

### 1. 添加 Makefile（可选）

```makefile
.PHONY: build test clean docker-build docker-up docker-down

build:
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/worker ./cmd/worker
	go build -o bin/embeddings ./cmd/embeddings

test:
	go test ./...

clean:
	rm -rf bin/
	rm -f *.exe

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down
```

### 2. 添加 .editorconfig（可选）

```ini
root = true

[*]
charset = utf-8
end_of_line = lf
insert_final_newline = true
indent_style = space
indent_size = 2

[*.go]
indent_size = 4

[*.{yml,yaml}]
indent_size = 2
```

### 3. 添加 LICENSE 文件

如果项目要开源，添加 LICENSE 文件。

---

## ✅ 总结

**最小改动方案（推荐）**：
- 更新 `.gitignore`
- 创建 `tests/` 目录
- 移动脚本到 `scripts/`
- 清理空目录

**这样既保持了现有结构的稳定性，又提升了项目的专业性。**

