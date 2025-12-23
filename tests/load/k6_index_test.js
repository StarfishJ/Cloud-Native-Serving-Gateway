import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 50,              // 并发用户数
  duration: '1m',       // 压测时长
  thresholds: {
    'checks{check:status_ok}': ['rate>0.99'], // 99% 以上是 200 或 429
    http_req_duration: ['p(95)<500'], // 95% 请求 < 500ms
  },
};

export default function () {
  const url = 'http://localhost:8080/index';
  const payload = JSON.stringify({
    title: 'k6 Load Test Document',
    content: 'This is a test document for k6 load testing, with enough content to trigger Worker + Kafka + Embeddings processing...',
  });

  const params = { headers: { 'Content-Type': 'application/json' } };

  const res = http.post(url, payload, params);

  check(res, {
    'status_ok': (r) => r.status === 200 || r.status === 429,
  });

  sleep(0.1); // 防止一瞬间把本机打爆
}