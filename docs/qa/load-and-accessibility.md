# Load and accessibility gates

Both run in the `stack` job of `.github/workflows/e2e.yml` on every pull request.

**Load** (`e2e/load/smoke.js`, k6). Thresholds: login p95 < 1 s (bcrypt cost 12 on a shared runner), course list
p95 < 300 ms, attempt submit p95 < 500 ms, checks > 99 %. The script creates and publishes its own test, so
never point it at production. Lab start and attempt submit also have their own check-rate thresholds: thousands of course
requests would otherwise hide a lab that never starts.

Lab start (p95 < 5 s, every start and end must succeed) runs on `LAB_ID`. CI looks up the code lab the dev seed publishes;
a code lab runs without a sandbox, so this covers access, quota, session creation and end, not the Pod. The answer to a
sandbox lab is sent before its Pod exists too, so Pod start time is not in this number on any stack
(`scripts/e2e-dev-lab.sh` waits for a real one). The author starts the labs, because they may open any lab, and only after
the login scenario ends: it signs in as the same person, and too many sign-ins push out the oldest session. By hand:

```bash
k6 run -e API_URL=http://localhost:8080 -e LEARNER_EMAIL=… -e AUTHOR_EMAIL=… -e SMOKE_PASSWORD=… \
  -e CAPTCHA_BYPASS_SECRET=… -e LAB_ID=<lab id> e2e/load/smoke.js
```

`PACE_SECONDS` makes each visitor pause between requests. CI leaves it at 0. `scripts/staging.sh test` uses 0.5, because the copy
runs with the live CPU limits (one CPU for the backend) and an unpaced run measures only that limit. It also triples
the time limits (`LIMIT_SCALE=3`): the copy shares four cores with the live site, and a gate that fails on noise gets skipped.

**Steady visitors** (`e2e/load/site.js`): home page 2/s, course page 8/s and course API 30/s for a minute, through the same
proxy as a real visitor. Run it with `scripts/staging.sh load`, which adds failed probes, restarts and CPU throttling
([../staging.md](../staging.md)). `HOME_RATE`, `COURSES_RATE`, `API_RATE` and `DURATION` change it.
Run `load` twice on a fresh copy and read the second run: the first minute after a start is several times slower.

Results on 26 Dec 2026, one frontend copy, no failed requests or probes in any run:

| Load | Home page, typical / 95% | Course page, typical / 95% |
|---|---|---|
| 10 pages/s, warmed up | 0.19 s / 0.36 s | 0.08 s / 0.24 s |
| 25 pages/s, right after a start | 3.8 s / 10.0 s | 2.3 s / 5.7 s |
| 25 pages/s, right after a start, two frontend copies | 1.0 s / 7.0 s | 0.6 s / 5.9 s |

**Watching a cluster under load.** Grafana > "MindForge load test" (`k8s/local-cluster-setup/monitoring/load-test-dashboard.json`)
shows Traefik rate and latency, CPU against the limit, throttling, failed probes and node CPU. A pass is no failed probes
and throttling near 0. Raise `PUBLIC_RATE_LIMIT_MAX` and `AUTH_RATE_LIMIT_MAX` on the stack under test first, or the run
measures 429 answers.

A container can be throttled while its average CPU is low: the kernel hands out the limit in 100 ms slices, so a 500m limit
is 50 ms of CPU per slice, and several threads or a probe that starts a shell and a client can spend that in a burst.
Compare the throttled share with the CPU panel before changing a limit.

**CPU per request.** On the k3s node, `sudo bash scripts/cpu-per-request.sh > docs/qa/cpu-per-request-$(date +%F).md`
prints CPU time per request for every pod and endpoint, with instructions, cycles and IPC when `perf` is installed. Baseline: [25 Dec 2026](cpu-per-request-2026-12-25.md); the landing page costs about 70 ms of frontend CPU, `/healthz` about 7 ms.

**Accessibility** (`e2e/tests/visitor/a11y.spec.ts`, axe). Fails on any serious or critical WCAG 2.1 AA
problem on the listed public and signed-in pages. Third-party frames (Turnstile) are left out.

**Tenant isolation**: [tenant-isolation-checklist.md](tenant-isolation-checklist.md).
