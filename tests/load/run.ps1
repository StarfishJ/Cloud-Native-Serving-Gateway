# k6 Load Test Runner
# This script runs k6 load tests without Prometheus output to avoid 404 errors

param(
    [string]$Script = "k6_index_test.js",
    [int]$VUs = 50,
    [string]$Duration = "1m"
)

Write-Host "Running k6 load test: $Script" -ForegroundColor Green
Write-Host "Configuration: $VUs VUs, Duration: $Duration" -ForegroundColor Yellow
Write-Host ""

# Run k6 without Prometheus output (to avoid 404 errors)
k6 run ".\tests\load\$Script"

