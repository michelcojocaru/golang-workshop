# Interest Service - REST API with Performance Testing

Part of **The Piggy Bank** online banking system architecture.

## Features

- ✅ RESTful API for interest policy management
- ✅ Interest calculation endpoint
- ✅ OpenTelemetry instrumentation (traces + metrics)
- ✅ Prometheus metrics export
- ✅ Comprehensive k6 performance tests
- ✅ Docker Compose for Jaeger tracing

---

## Quick Start

### 1. Start Jaeger (for traces)
```bash
docker-compose up -d
```

Jaeger UI will be available at: http://localhost:16686

### 2. Start the Interest Service
```bash
go run cmd/main.go
```

Server starts on: http://localhost:8080

### 3. Run Performance Tests
```bash
./run-all-tests.sh
```

Or run individual tests:
```bash
k6 run tests/k6-load-test.js    # Load test
k6 run tests/k6-spike-test.js   # Spike test
k6 run tests/k6-stress-test.js  # Stress test
```

---

## Project Structure

```
interest-service/
├── cmd/
│   └── main.go                 # Entry point with OpenTelemetry setup
├── internal/
│   └── interest/
│       └── handler.go          # HTTP handlers (internal)
├── pkg/
│   └── models/
│       └── models.go           # Data models (exportable)
├── tests/
│   ├── k6-load-test.js         # Gradual load test
│   ├── k6-spike-test.js        # Traffic spike test
│   ├── k6-stress-test.js       # Breaking point test
│   ├── results-load.json       # Load test results (generated)
│   ├── results-spike.json      # Spike test results (generated)
│   └── results-stress.json     # Stress test results (generated)
├── docker-compose.yml          # Jaeger tracing setup
├── run-all-tests.sh            # Script to run all tests
├── TESTING.md                  # Detailed testing guide
├── go.mod
└── postman_collection.json     # Postman API tests

```

---

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/policies` | List all interest policies |
| GET | `/api/v1/policies/{id}` | Get policy by ID |
| POST | `/api/v1/policies` | Create new policy |
| PUT | `/api/v1/policies/{id}` | Update policy |
| DELETE | `/api/v1/policies/{id}` | Delete policy |
| POST | `/api/v1/calculate` | Calculate interest |
| GET | `/metrics` | Prometheus metrics |

---

## Performance Test Results

Results are automatically saved to `tests/` folder:

- **`results-load.json`** - Full load test metrics
- **`results-spike.json`** - Spike test metrics
- **`results-stress.json`** - Stress test metrics
- **`summary-load.txt`** - Human-readable load test summary

### Sample Results (from last run)

```
Test Duration: 181.7s
Total Requests: 11,118
Requests/sec: 61.20
Success Rate: 100.00%
Avg Duration: 474.83µs
p95 Duration: 1.20ms
p99 Duration: (see JSON)
```

---

## Observability

### Metrics (Prometheus)
Access metrics at: http://localhost:8080/metrics

Key metrics:
- `http_requests_total` - Total request count
- `http_request_duration_seconds_bucket` - Latency distribution
- `http_active_requests` - Current active requests
- `http_errors_total` - Error count

### Traces (Jaeger)
1. Start Jaeger: `docker-compose up -d`
2. View traces at: http://localhost:16686
3. Select service: `interest-service`
4. View request traces with timing breakdowns

---

## Testing Guide

See [TESTING.md](TESTING.md) for detailed testing instructions including:
- How to interpret test results
- Performance improvement recommendations
- Troubleshooting guide

---

## Development

### Run locally
```bash
go run cmd/main.go
```

### Build binary
```bash
go build -o interest-service cmd/main.go
./interest-service
```

### Run tests with Postman
Import `postman_collection.json` into Postman and test all endpoints.

---

## Architecture

This service follows **The Piggy Bank** architecture principles:
- Domain-Driven Design (DDD)
- Microservices pattern
- Event-driven communication (via message broker)
- CQRS for read/write separation
- OpenTelemetry for observability

See `hw5-michel-cojocaru.pdf` for complete architecture documentation.

---

## Requirements

- Go 1.22+
- Docker (for Jaeger)
- k6 (for performance testing)

---

## Author

Michel Cojocaru - Software Architecture Course Homework #5
