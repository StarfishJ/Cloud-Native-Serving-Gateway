# Rate Limiting test script

Write-Host "=== Test Rate Limiting ===" -ForegroundColor Green
Write-Host ""

$apiKey = "test-key-123"
$baseUrl = "http://localhost:8080"

Write-Host "Test Configuration:" -ForegroundColor Yellow
Write-Host "  API Key: $apiKey"
Write-Host "  Limit: 100 requests/minute"
Write-Host "  Burst: 100 requests"
Write-Host ""

# Test 1: normal request (should succeed)
Write-Host "1. Test normal request (first 5 requests should succeed)..." -ForegroundColor Yellow
$successCount = 0
for ($i = 1; $i -le 5; $i++) {
    try {
        $headers = @{
            "X-API-Key" = $apiKey
        }
        $response = Invoke-WebRequest -Uri "$baseUrl/search?query=test" -Method GET -Headers $headers
        $remaining = $response.Headers.'X-RateLimit-Remaining'
        Write-Host "  Request $i : ✓ Success (remaining: $remaining)" -ForegroundColor Green
        $successCount++
        Start-Sleep -Milliseconds 200
    } catch {
        Write-Host "  Request $i : ✗ Failed: $_" -ForegroundColor Red
    }
}

Write-Host ""

# Test 2: quickly send many requests (test rate limiting)
Write-Host "2. Test rate limiting (quickly send 105 requests, should be limited starting from the 101st request)..." -ForegroundColor Yellow
$rateLimited = 0
$success = 0

for ($i = 1; $i -le 105; $i++) {
    try {
        $headers = @{
            "X-API-Key" = $apiKey
        }
        $response = Invoke-WebRequest -Uri "$baseUrl/search?query=test" -Method GET -Headers $headers -UseBasicParsing -ErrorAction Stop
        
        if ($response.StatusCode -eq 200) {
            $success++
            if ($i % 10 -eq 0) {
                $remaining = $response.Headers.'X-RateLimit-Remaining'
                Write-Host "  Request $i : ✓ Success (remaining: $remaining)" -ForegroundColor Green
            }
        }
    } catch {
        if ($_.Exception.Response.StatusCode -eq 429) {
            $rateLimited++
            if ($rateLimited -eq 1) {
                Write-Host "  Request $i : ✗ Rate Limited (HTTP 429)" -ForegroundColor Red
                try {
                    $retryAfter = $_.Exception.Response.Headers.'Retry-After'
                    if ($retryAfter) {
                        Write-Host "  Retry-After: $retryAfter seconds" -ForegroundColor Yellow
                    } else {
                        Write-Host "  Retry-After: (header not found)" -ForegroundColor Yellow
                    }
                } catch {
                    Write-Host "  Retry-After: (unable to read)" -ForegroundColor Yellow
                }
            }
        } else {
            Write-Host "  Request $i : ✗ Error: $_" -ForegroundColor Red
        }
    }
}

Write-Host ""
Write-Host "Test Results:" -ForegroundColor Cyan
Write-Host "  Successful Requests: $success"
Write-Host "  Rate Limited Requests: $rateLimited"
Write-Host ""

# Test 3: check response headers
Write-Host "3. Check response headers..." -ForegroundColor Yellow
try {
    $headers = @{
        "X-API-Key" = $apiKey
    }
    $response = Invoke-WebRequest -Uri "$baseUrl/search?query=test" -Method GET -Headers $headers -UseBasicParsing
    
    Write-Host "  X-RateLimit-Limit: $($response.Headers.'X-RateLimit-Limit')" -ForegroundColor Green
    Write-Host "  X-RateLimit-Remaining: $($response.Headers.'X-RateLimit-Remaining')" -ForegroundColor Green
    Write-Host "  X-RateLimit-Window: $($response.Headers.'X-RateLimit-Window')" -ForegroundColor Green
} catch {
    if ($_.Exception.Response.StatusCode -eq 429) {
        Write-Host "  ✗ Rate Limited (HTTP 429)" -ForegroundColor Red
        $errorResponse = $_.Exception.Response
        try {
            $stream = $errorResponse.GetResponseStream()
            $reader = New-Object System.IO.StreamReader($stream)
            $body = $reader.ReadToEnd()
            Write-Host "  Response: $body" -ForegroundColor Yellow
        } catch {
            Write-Host "  (Unable to read error response)" -ForegroundColor Yellow
        }
    } else {
        Write-Host "  ✗ Failed: $_" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "=== Test Completed ===" -ForegroundColor Green

