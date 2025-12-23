# Load Testing with k6

This directory contains k6 load testing scripts for the Cloud-Native Serving Gateway.

## Scripts

- `k6_index_test.js` - Load test for the `/index` endpoint

## Usage

### Recommended: Use the PowerShell Script

```powershell
.\tests\load\run.ps1
```

This script runs k6 without Prometheus output to avoid 404 errors.

### Direct k6 Command

```powershell
k6 run .\tests\load\k6_index_test.js
```

### With Prometheus Output (Not Recommended)

⚠️ **Warning**: Prometheus doesn't support remote write by default, so you will see 404 errors. This doesn't affect test results but creates noise in the output.

```powershell
# Don't use this unless you have a Prometheus remote write endpoint configured
k6 run --out experimental-prometheus-rw=http://localhost:9090/api/v1/write .\tests\load\k6_index_test.js
```

## Expected Results

**Configuration**: 50 VUs, 1 minute duration

**Expected Output**:
- **QPS**: ~460-500 requests/second
- **P95 Latency**: < 10ms
- **Success Rate**: 100% (200 or 429 status codes)
- **Total Requests**: ~28,000 requests

## Understanding the Results

### Key Metrics

- **`http_reqs`**: Total HTTP requests and requests per second
- **`http_req_duration`**: Request latency distribution (P50, P90, P95, P99)
- **`checks{status is 200 or 429}`**: Success rate (200 or 429 are both acceptable)
- **`http_req_failed`**: This metric counts 429 as "failed" (non-2xx), but our check correctly treats 429 as acceptable

### Why 429 is Acceptable

- 429 (Too Many Requests) indicates rate limiting is working correctly
- The system is protecting itself from overload
- This is expected behavior under high load

## Adjusting Test Parameters

Edit `k6_index_test.js` to change:

- **`vus`**: Number of concurrent virtual users
- **`duration`**: Test duration (e.g., '1m', '5m', '30s')
- **`thresholds`**: Performance thresholds

Example:
```js
export const options = {
  vus: 100,           // Increase to 100 concurrent users
  duration: '2m',     // Run for 2 minutes
  thresholds: {
    'checks{status is 200 or 429}': ['rate>0.99'],
    http_req_duration: ['p(95)<100'], // Stricter latency requirement
  },
};
```

## Troubleshooting

### 404 Errors from Prometheus

If you see `ERRO Failed to send the time series data to the endpoint`, this is because Prometheus doesn't support remote write by default. This doesn't affect the test results - k6 will still output all metrics to the terminal.

**Solution**: Remove the `--out experimental-prometheus-rw` parameter or ignore the errors.

### High Failure Rate

If you see high `http_req_failed` rate:
- Check if rate limiting is too aggressive
- Verify all services are running: `docker-compose ps`
- Check Gateway logs: `docker-compose logs gateway`

### Low QPS

If QPS is lower than expected:
- Check system resources (CPU, memory)
- Verify Kafka and Worker are processing messages
- Check for bottlenecks in logs

