import http from 'k6/http';
import { check, fail, sleep } from 'k6';

const API = __ENV.API_URL || 'http://localhost:8080';
const PACE = Number(__ENV.PACE_SECONDS || 0);
const p95 = (ms) => `p(95)<${ms * Number(__ENV.LIMIT_SCALE || 1)}`;
const JSON_HEADERS = { 'Content-Type': 'application/json' };

export const options = {
  noCookiesReset: true,
  scenarios: {
    login: { executor: 'constant-vus', vus: 2, duration: '20s', exec: 'login' },
    courses: { executor: 'constant-vus', vus: 5, duration: '30s', exec: 'courses' },
    attempt: { executor: 'per-vu-iterations', vus: 1, iterations: 100, maxDuration: '1m', exec: 'attempt' },
    ...(__ENV.LAB_ID ? { lab: { executor: 'per-vu-iterations', startTime: '25s', vus: 1, iterations: 3, maxDuration: '3m', exec: 'lab' } } : {}),
  },
  thresholds: {
    checks: ['rate>0.99'],
    'checks{scenario:attempt}': ['rate>0.99'],
    'http_req_duration{name:login}': [p95(1000)],
    'http_req_duration{name:courses}': [p95(300)],
    'http_req_duration{name:submit}': [p95(500)],
    'http_reqs{name:submit}': ['count>90'],
    ...(__ENV.LAB_ID ? { 'http_req_duration{name:lab}': ['p(95)<5000'], 'checks{scenario:lab}': ['rate==1'], 'http_reqs{name:lab}': ['count>2'] } : {}),
  },
};

function send(method, path, body, name) {
  return http.request(method, `${API}${path}`, body === undefined ? null : JSON.stringify(body), {
    headers: { ...JSON_HEADERS, 'X-CSRF-Token': (http.cookieJar().cookiesForURL(API).csrf_token || [''])[0] },
    tags: { name: name || 'other' },
  });
}

function signIn(email) {
  return http.post(`${API}/api/auth/login`, JSON.stringify({ email, password: __ENV.SMOKE_PASSWORD }), {
    headers: { ...JSON_HEADERS, 'X-Captcha-Bypass': __ENV.CAPTCHA_BYPASS_SECRET || '' },
    tags: { name: 'login' },
  });
}

function must(res, what) {
  if (res.status < 200 || res.status > 299) fail(`${what}: ${res.status} ${res.body}`);
  const body = res.json();
  return body.data ?? body;
}

export function setup() {
  must(signIn(__ENV.LEARNER_EMAIL), 'learner sign-in');
  const learner = must(send('GET', '/api/auth/me'), 'learner profile');
  must(signIn(__ENV.AUTHOR_EMAIL), 'author sign-in');
  const question = must(
    send('POST', '/api/questions', {
      type: 'mcq',
      title: 'Load smoke',
      difficulty: 'beginner',
      content: { prompt: '1 + 1?', options: [{ id: 'a', text: '2', is_correct: true }, { id: 'b', text: '3', is_correct: false }] },
    }),
    'create question',
  );
  const assessment = must(send('POST', '/api/assessments', { title: `Load smoke ${Date.now()}`, duration_minutes: 30, max_attempts: 100 }), 'create assessment');
  must(send('POST', `/api/assessments/${assessment.id}/questions`, { question_id: question.id }), 'add question');
  must(send('POST', `/api/assessments/${assessment.id}/status`, { status: 'published' }), 'publish');
  must(send('POST', `/api/assessments/${assessment.id}/assignments`, { assignee_type: 'user', assignee_ids: [learner.id || learner.user.id] }), 'assign');
  return { assessmentId: assessment.id };
}

export function login() {
  check(signIn(__ENV.AUTHOR_EMAIL), { 'login 200': (r) => r.status === 200 });
  sleep(PACE);
}

export function courses() {
  check(send('GET', '/api/public/courses', undefined, 'courses'), { 'courses 200': (r) => r.status === 200 });
  sleep(PACE);
}

let signedIn = false;

function ensureSignedIn(email) {
  if (!signedIn) must(signIn(email), 'sign-in');
  signedIn = true;
}

export function attempt({ assessmentId }) {
  ensureSignedIn(__ENV.LEARNER_EMAIL);
  const started = must(send('POST', `/api/assessments/${assessmentId}/attempts`, {}), 'start attempt');
  const base = `/api/attempts/${started.attempt.id}`;
  const session_token = started.session_token;
  const saved = send('PUT', `${base}/answers`, {
    assessment_question_id: started.questions[0].assessment_question_id,
    answer: { selected: ['a'] },
    time_spent_seconds: 1,
    session_token,
  });
  check(saved, { 'answer saved': (r) => r.status === 200 });
  check(send('POST', `${base}/submit`, { session_token }, 'submit'), { 'submitted': (r) => r.status === 200 || r.status === 202 });
}

export function lab() {
  ensureSignedIn(__ENV.AUTHOR_EMAIL);
  const res = send('POST', `/api/labs/${__ENV.LAB_ID}/sessions`, {}, 'lab');
  if (check(res, { 'lab started': (r) => r.status >= 200 && r.status < 300 })) {
    check(send('POST', `/api/labs/sessions/${must(res, 'start lab').id}/end`, {}), { 'lab ended': (r) => r.status >= 200 && r.status < 300 });
  }
}
