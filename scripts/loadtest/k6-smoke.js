import http from 'k6/http';
import { check } from 'k6';

// Local/staging smoke: 200 pre-allocated VUs, 50 RPS for 30s against /healthz.
// Usage: BASE_URL=http://pilot.localhost:8090 k6 run scripts/loadtest/k6-smoke.js
export const options = {
  scenarios: {
    r1_api: {
      executor: 'constant-arrival-rate',
      rate: 50,
      timeUnit: '1s',
      duration: '30s',
      preAllocatedVUs: 200,
      maxVUs: 200,
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<300'],
    checks: ['rate==1'],
  },
};

export default function () {
  const res = http.get(`${__ENV.BASE_URL}/healthz`);
  check(res, { 'healthz 200': (r) => r.status === 200 });
}
