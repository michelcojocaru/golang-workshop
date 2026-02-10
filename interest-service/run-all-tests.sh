#!/bin/bash
# Script to run all k6 performance tests and save results

echo "===================================="
echo "Running Performance Tests Suite"
echo "===================================="
echo ""

# Check if server is running
if ! curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "❌ Error: Server is not running on http://localhost:8080"
    echo "Please start the server first:"
    echo "  cd interest-service"
    echo "  go run cmd/main.go"
    exit 1
fi

echo "✓ Server is running"
echo ""

# Create tests directory if it doesn't exist
mkdir -p tests

# Run Load Test
echo "1️⃣  Running Load Test..."
k6 run tests/k6-load-test.js
echo ""

# Run Spike Test
echo "2️⃣  Running Spike Test..."
k6 run tests/k6-spike-test.js
echo ""

# Run Stress Test
echo "3️⃣  Running Stress Test..."
k6 run tests/k6-stress-test.js
echo ""

# Summary
echo "===================================="
echo "✅ All tests completed!"
echo "===================================="
echo ""
echo "Results saved in tests/ directory:"
ls -lh tests/results-*.json tests/summary-*.txt 2>/dev/null || echo "  (check tests/ folder)"
echo ""
echo "View traces at: http://localhost:16686 (if Jaeger is running)"
echo ""
