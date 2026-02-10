// K6 Spike Test for Interest Service
// Tests how the service handles sudden traffic spikes

import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 10 },   // Normal load
    { duration: '10s', target: 200 },  // Spike to 200 users
    { duration: '30s', target: 200 },  // Stay at 200 users
    { duration: '10s', target: 10 },   // Scale down
    { duration: '10s', target: 0 },    // Recovery
  ],
};

const BASE_URL = 'http://localhost:8080';

export default function () {
  // Focus on the most critical endpoint
  const calcPayload = JSON.stringify({
    account_id: `ACC-${__VU}-${__ITER}`,
    balance: 10000.0,
    policy_id: 'policy-002',
    days: 30,
  });

  const params = {
    headers: { 'Content-Type': 'application/json' },
  };

  let res = http.post(`${BASE_URL}/api/v1/calculate`, calcPayload, params);

  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time under 1s': (r) => r.timings.duration < 1000,
  });

  sleep(0.5);
}

export function handleSummary(data) {
  return {
    'stdout': '', // K6 will print default summary
    'tests/results-spike.json': JSON.stringify(data, null, 2),
  };
}
