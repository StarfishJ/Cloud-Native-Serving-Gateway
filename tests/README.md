# Tests Directory

This directory contains all test files for the Cloud-Native Serving Gateway project.

## Directory Structure

```
tests/
├── integration/          # Integration tests
│   ├── test_grpc_client.go
│   ├── test_grpc.ps1
│   ├── test_grpc_local.ps1
│   ├── test_kafka.ps1
│   ├── test_ratelimit.ps1
│   └── test.ps1
│
└── load/                # Load testing scripts
    └── k6_index_test.js
```

## Integration Tests

### gRPC Tests
- `test_grpc_client.go` - Go client for testing gRPC Embeddings service
- `test_grpc.ps1` - PowerShell script for testing gRPC integration
- `test_grpc_local.ps1` - Local gRPC testing without Docker

### Kafka Tests
- `test_kafka.ps1` - Test Kafka message queue integration

### Rate Limiting Tests
- `test_ratelimit.ps1` - Test rate limiting functionality

### General Tests
- `test.ps1` - General API endpoint tests

## Load Tests

### k6 Load Testing
- `k6_index_test.js` - k6 script for load testing `/index` endpoint

**Usage**:
```powershell
k6 run .\tests\load\k6_index_test.js
```

## Running Tests

### Prerequisites
- All services must be running (via `docker-compose up -d`)
- For gRPC tests: Embeddings service must be accessible
- For k6 tests: Install k6 (`choco install k6` or download from k6.io)

### Run Integration Tests
```powershell
# Run all integration tests
cd tests/integration
.\test.ps1
.\test_grpc.ps1
.\test_kafka.ps1
.\test_ratelimit.ps1
```

### Run Load Tests
```powershell
k6 run .\tests\load\k6_index_test.js
```

## Test Results

Expected results:
- **Integration tests**: All endpoints return 200 OK
- **Load tests**: 460+ QPS, P95 < 5ms, 100% success rate (200 or 429)

