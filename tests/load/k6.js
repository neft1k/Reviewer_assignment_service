import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 10,
  duration: '30s',
};

export default function () {
  const payload = JSON.stringify({
    pull_request_id: `pr-${__ITER}-${__VU}`,
    pull_request_name: 'load-test',
    author_id: 'u1',
  });

  const res = http.post(`${__ENV.BASE_URL}/pullRequest/create`, payload, {
    headers: { 'Content-Type': 'application/json' },
  });

  check(res, { 'status 201': (r) => r.status === 201 });
  sleep(1);
}
