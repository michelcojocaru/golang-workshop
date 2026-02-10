# Performance Testing Guide - Interest Service

This guide explains how to run performance tests for the Interest Service using k6.

## Prerequisites

1. **Install k6** (if not already installed):
   ```bash
   brew install k6
   ```

2. **Start the Interest Service**:
   ```bash
   cd interest-service
   go run cmd/main.go
   ```

   Keep the server running in this terminal. You should see:
   ```
   Server running on http://localhost:8080
   ```

## Test Types

### 1. Load Test (Gradual Increase)
**Purpose**: Tests how the service handles gradually increasing load.

**Profile**:
- 30s: Ramp to 10 users
- 1m: Ramp to 50 users
- 1m: Ramp to 100 users
- 30s: Ramp down to 0

**Run**:
```bash
k6 run tests/k6-load-test.js
```

**What it tests**:
- All endpoints (health, policies, calculate)
- Normal user behavior (reads + calculations)
- Response times under normal load
- Error rates

---

### 2. Spike Test (Sudden Traffic Burst)
**Purpose**: Tests how the service handles sudden traffic spikes.

**Profile**:
- 10s: Normal load (10 users)
- 10s: Spike to 200 users instantly
- 30s: Stay at 200 users
- 10s: Scale down to 10
- 10s: Recovery to 0

**Run**:
```bash
k6 run tests/k6-spike-test.js
```

**What it tests**:
- Response to sudden traffic increase
- Recovery after spike
- Focus on `/calculate` endpoint (most complex)

---

### 3. Stress Test (Breaking Point)
**Purpose**: Pushes the system beyond normal capacity to find the breaking point.

**Profile**:
- 1m: Warm up to 50 users
- 2m: Scale to 100 users
- 2m: Push to 200 users
- 2m: Increase to 300 users
- 2m: Stress at 400 users
- 1m: Recovery

**Run**:
```bash
k6 run tests/k6-stress-test.js
```

**What it tests**:
- Maximum capacity
- When/how the system starts failing
- Realistic traffic mix (40% health, 30% reads, 30% calculations)

---

## Running All Tests (Sequential)

Open a **second terminal** (keep server running in first), then:

```bash
cd interest-service

# Run all tests
echo "=== LOAD TEST ===" && k6 run tests/k6-load-test.js > results-load.txt
echo "=== SPIKE TEST ===" && k6 run tests/k6-spike-test.js > results-spike.txt
echo "=== STRESS TEST ===" && k6 run tests/k6-stress-test.js > results-stress.txt

echo "✓ All tests completed. Results saved in results-*.txt"
```

---

## Understanding Results

### Key Metrics

| Metric | Good | Warning | Critical |
|--------|------|---------|----------|
| **p95 latency** | < 500ms | 500-1000ms | > 1000ms |
| **Error rate** | < 1% | 1-5% | > 5% |
| **Requests/sec** | Higher is better | - | - |

### What to Look For

1. **Load Test**: Should handle 100 users with <500ms p95 and <1% errors
2. **Spike Test**: Should recover gracefully, errors <10% during spike
3. **Stress Test**: Find the breaking point (when errors spike or latency explodes)

---

## Troubleshooting

### Error: "connection refused"
**Problem**: Server is not running.
**Solution**: Start the server in a separate terminal:
```bash
cd interest-service
go run cmd/main.go
```

### High Error Rates
**Possible causes**:
- Server crashed (check server terminal)
- System resources exhausted (CPU/memory)
- Test load too high for local machine

### Slow Response Times
**Possible causes**:
- No optimization (expected for first version)
- Competing processes (close other apps)
- Synchronous operations blocking (needs async processing)

---

## Next Steps: Performance Improvements

Based on test results, consider:

1. **Add caching** (Redis) for policy lookups
2. **Use connection pooling** for database
3. **Implement rate limiting** to prevent overload
4. **Add horizontal scaling** (multiple instances behind load balancer)
5. **Optimize calculation logic** (batch processing)

---

## Viewing Real-Time Metrics

While tests run, open another terminal and check Prometheus metrics:

```bash
curl http://localhost:8080/metrics
```

Key metrics to watch:
- `http_requests_total` - Total request count
- `http_request_duration_seconds_bucket` - Latency distribution
- `http_active_requests` - Current load
- `http_errors_total` - Error count
