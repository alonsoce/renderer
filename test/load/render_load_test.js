import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 10,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.02'],
    http_req_duration: ['p(95)<3000'],
  },
};

const target = __ENV.TARGET_URL || 'http://host.docker.internal:8080/render';
const page = __ENV.PAGE_URL || 'https://example.com';

export default function () {
  const payload = JSON.stringify({
    url: page,
    width: 1280,
    height: 720,
    timeoutMs: 10000,
    fullPage: false,
    deviceScaleFactor: 1,
  });

  const res = http.post(target, payload, {
    headers: { 'Content-Type': 'application/json' },
    timeout: '12s',
  });

  check(res, {
    'status is 200': (r) => r.status === 200,
    'content-type is png': (r) => (r.headers['Content-Type'] || '').includes('image/png'),
    'body is not empty': (r) => r.body && r.body.length > 0,
  });

  sleep(0.2);
}
