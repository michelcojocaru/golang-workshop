// K6 Stress Test for Interest Service
// Pushes the system beyond normal capacity to find the breaking point

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Stress test configuration - gradually increase load until system breaks
export const options = {
  stages: [
    { duration: '1m', target: 50 },   // Warm up to 50 users
    { duration: '2m', target: 100 },  // Scale to 100 users
    { duration: '2m', target: 150 },  // Push to 150 users
    { duration: '2m', target: 200 },  // Breaking point test: 200 users
    { duration: '1m', target: 0 },    // Recovery
  ],
  thresholds: {
    // More relaxed thresholds for stress testing
    http_req_duration: ['p(95)<2000'], // 95% under 2s (stress conditions)
    http_req_failed: ['rate<0.10'],    // Allow up to 10% errors under stress
  },
};

const BASE_URL = 'http://localhost:8080';

export default function () {
  // Mix of different endpoint types to simulate realistic load
  const testType = Math.random();

  if (testType < 0.4) {
    // 40% - Health checks (lightest)
    let res = http.get(`${BASE_URL}/health`);
    check(res, {
      'health status 200': (r) => r.status === 200,
    }) || errorRate.add(1);

  } else if (testType < 0.7) {
    // 30% - Read operations (policies)
    let res = http.get(`${BASE_URL}/api/v1/policies`);
    check(res, {
      'policies status 200': (r) => r.status === 200,
    }) || errorRate.add(1);

  } else {
    // 30% - Heavy operations (interest calculations)
    const payload = JSON.stringify({
      account_id: `STRESS-ACC-${__VU}-${__ITER}`,
      balance: 10000.0,
      policy_id: 'policy-002',
      days: 30,
    });

    const params = {
      headers: { 'Content-Type': 'application/json' },
    };

    let res = http.post(`${BASE_URL}/api/v1/calculate`, payload, params);
    check(res, {
      'calculate status 200': (r) => r.status === 200,
      'response under 5s': (r) => r.timings.duration < 5000,
    }) || errorRate.add(1);
  }

  // Minimal sleep to maximize stress
  sleep(0.1);
}

export function handleSummary(data) {
  console.log('\n==============================================');
  console.log('  K6 STRESS TEST RESULTS - Interest Service');
  console.log('==============================================\n');

  const duration = data.state.testRunDurationMs / 1000;
  const totalReqs = data.metrics.http_reqs.values.count;
  const failedReqs = data.metrics.http_req_failed ?
    Math.round(data.metrics.http_req_failed.values.rate * totalReqs) : 0;

  console.log(`Test Duration:    ${duration.toFixed(0)}s`);
  console.log(`Total Requests:   ${totalReqs}`);
  console.log(`Failed Requests:  ${failedReqs} (${(data.metrics.http_req_failed?.values.rate * 100 || 0).toFixed(2)}%)`);
  console.log(`Requests/sec:     ${data.metrics.http_reqs.values.rate.toFixed(2)}`);
  console.log(`\nResponse Times:`);
  console.log(`  Average:        ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms`);
  console.log(`  Median (p50):   ${data.metrics.http_req_duration.values.med.toFixed(2)}ms`);
  console.log(`  p90:            ${data.metrics.http_req_duration.values['p(90)'].toFixed(2)}ms`);
  console.log(`  p95:            ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms`);
  console.log(`  p99:            ${(data.metrics.http_req_duration.values['p(99)'] || 0).toFixed(2)}ms`);
  console.log(`  Max:            ${data.metrics.http_req_duration.values.max.toFixed(2)}ms`);
  console.log(`\nVirtual Users:`);
  console.log(`  Peak:           ${data.metrics.vus_max.values.max}`);
  console.log(`  Iterations:     ${data.metrics.iterations.values.count}`);
  console.log('\n==============================================\n');

  return {
    'stdout': '', // Suppress default output since we printed custom summary
    'tests/results-stress.json': JSON.stringify(data, null, 2),
  };
}
