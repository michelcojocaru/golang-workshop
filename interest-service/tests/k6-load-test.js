// K6 Load Test for Interest Service
// This script tests all endpoints with gradually increasing load

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Test configuration
export const options = {
  stages: [
    { duration: '30s', target: 10 },  // Ramp up to 10 users
    { duration: '1m', target: 50 },   // Ramp up to 50 users
    { duration: '1m', target: 100 },  // Ramp up to 100 users
    { duration: '30s', target: 0 },   // Ramp down to 0 users
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'], // 95% of requests should be below 500ms
    http_req_failed: ['rate<0.01'],   // Error rate should be less than 1%
    errors: ['rate<0.1'],             // Custom error rate
  },
};

const BASE_URL = 'http://localhost:8080';

export default function () {
  // Test 1: Health Check (lightest endpoint)
  let healthRes = http.get(`${BASE_URL}/health`);
  check(healthRes, {
    'health check status is 200': (r) => r.status === 200,
    'health check has status field': (r) => JSON.parse(r.body).status === 'healthy',
  }) || errorRate.add(1);

  sleep(0.5);

  // Test 2: Get All Policies (read operation)
  let policiesRes = http.get(`${BASE_URL}/api/v1/policies`);
  check(policiesRes, {
    'get policies status is 200': (r) => r.status === 200,
    'get policies returns array': (r) => Array.isArray(JSON.parse(r.body)),
    'response time < 200ms': (r) => r.timings.duration < 200,
  }) || errorRate.add(1);

  sleep(1);

  // Test 3: Get Single Policy (read operation with parameter)
  let policyRes = http.get(`${BASE_URL}/api/v1/policies/policy-001`);
  check(policyRes, {
    'get policy status is 200': (r) => r.status === 200,
    'get policy has id field': (r) => JSON.parse(r.body).id === 'policy-001',
  }) || errorRate.add(1);

  sleep(0.5);

  // Test 4: Calculate Interest (business logic endpoint)
  const calcPayload = JSON.stringify({
    account_id: `ACC-${__VU}-${__ITER}`,
    balance: 5000.0,
    policy_id: 'policy-002',
    days: 30,
  });

  const calcParams = {
    headers: { 'Content-Type': 'application/json' },
  };

  let calcRes = http.post(`${BASE_URL}/api/v1/calculate`, calcPayload, calcParams);
  check(calcRes, {
    'calculate status is 200': (r) => r.status === 200,
    'calculate returns interest_amount': (r) => JSON.parse(r.body).interest_amount > 0,
    'calculate returns new_balance': (r) => JSON.parse(r.body).new_balance > 5000,
  }) || errorRate.add(1);

  sleep(1);

  // Test 5: Create Policy (write operation - less frequent)
  if (__ITER % 10 === 0) { // Only every 10th iteration
    const newPolicyId = `policy-test-${__VU}-${__ITER}`;
    const createPayload = JSON.stringify({
      id: newPolicyId,
      name: `Test Policy ${__VU}-${__ITER}`,
      rate: 2.0,
      min_balance: 100.0,
      description: 'Test policy for load testing',
      is_active: true,
    });

    let createRes = http.post(`${BASE_URL}/api/v1/policies`, createPayload, calcParams);
    check(createRes, {
      'create policy status is 201': (r) => r.status === 201 || r.status === 409, // 409 if already exists
    }) || errorRate.add(1);

    sleep(0.5);

    // Clean up: delete the policy
    http.del(`${BASE_URL}/api/v1/policies/${newPolicyId}`);
  }
}

export function handleSummary(data) {
  return {
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
    'tests/results-load.json': JSON.stringify(data, null, 2),
    'tests/summary-load.txt': textSummary(data, { indent: ' ', enableColors: false }),
  };
}

function textSummary(data, options) {
  // Simple summary formatter with safe property access
  const errorRate = data.metrics.errors && data.metrics.errors.values && data.metrics.errors.values.rate
    ? (data.metrics.errors.values.rate * 100).toFixed(2)
    : '0.00';

  return `
==================================================
K6 Load Test Results - Interest Service
==================================================

Test Duration: ${(data.state.testRunDurationMs / 1000).toFixed(1)}s
Total Requests: ${data.metrics.http_reqs.values.count}

HTTP Metrics:
  - Requests/sec: ${data.metrics.http_reqs.values.rate.toFixed(2)}
  - Success Rate: ${((1 - (data.metrics.http_req_failed?.values?.rate || 0)) * 100).toFixed(2)}%
  - Avg Duration: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms
  - p95 Duration: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms
  - p99 Duration: ${(data.metrics.http_req_duration.values['p(99)'] || 0).toFixed(2)}ms

VU Metrics:
  - Max VUs: ${data.metrics.vus_max.values.max}
  - Iterations: ${data.metrics.iterations.values.count}

Custom Metrics:
  - Error Rate: ${errorRate}%

==================================================
`;
}
