# Load and accessibility gates

Both run in the `stack` job of `.github/workflows/e2e.yml` on every pull request.

**Load** (`e2e/load/smoke.js`, k6). Thresholds: login p95 < 1 s (bcrypt cost 12 on a shared runner), course list
p95 < 300 ms, attempt submit p95 < 500 ms, checks > 99 %. The script creates and publishes its own test, so
never point it at production. The lab-start scenario (p95 < 5 s) needs a cluster and is skipped in CI; run it
against a dev stack:

```bash
k6 run -e API_URL=http://localhost:8080 -e LEARNER_EMAIL=… -e AUTHOR_EMAIL=… -e SMOKE_PASSWORD=… \
  -e CAPTCHA_BYPASS_SECRET=… -e LAB_ID=<lab id> e2e/load/smoke.js
```

**Accessibility** (`e2e/tests/visitor/a11y.spec.ts`, axe). Fails on any serious or critical WCAG 2.1 AA
problem on the listed public and signed-in pages. Third-party frames (Turnstile) are left out.

**Tenant isolation**: [tenant-isolation-checklist.md](tenant-isolation-checklist.md).
