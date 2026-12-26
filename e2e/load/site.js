import http from 'k6/http';
import { check } from 'k6';

const SITE = __ENV.SITE_URL || 'http://127.0.0.1';
const API = __ENV.API_URL;
const headers = __ENV.SITE_HOST ? { Host: __ENV.SITE_HOST } : {};
const steady = (exec, rate) => ({ executor: 'constant-arrival-rate', exec, rate, timeUnit: '1s', duration: __ENV.DURATION || '60s', preAllocatedVUs: 60, maxVUs: 60 });

export const options = {
  scenarios: {
    home: steady('home', Number(__ENV.HOME_RATE || 5)),
    courses: steady('courses', Number(__ENV.COURSES_RATE || 20)),
    api: steady('api', Number(__ENV.API_RATE || 30)),
  },
  thresholds: {
    checks: ['rate>0.99'],
    dropped_iterations: ['count<10'],
    'http_req_duration{name:home}': ['p(95)<2000'],
    'http_req_duration{name:courses}': ['p(95)<2000'],
    'http_req_duration{name:api}': ['p(95)<500'],
  },
};

const ok = { 'answered 200': (r) => r.status === 200 };

export function home() {
  check(http.get(`${SITE}/`, { headers, tags: { name: 'home' } }), ok);
}

export function courses() {
  check(http.get(`${SITE}/courses`, { headers, tags: { name: 'courses' } }), ok);
}

export function api() {
  check(http.get(`${API}/api/public/courses`, { tags: { name: 'api' } }), ok);
}
