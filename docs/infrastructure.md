# Infrastructure

Project file structure, all environment variables, AI rules, payments, and security constraints for infrastructure-level concerns.

---

## Project Structure

See [README.md](../README.md)'s "Project Structure" section for the current, authoritative file tree — 37 domain packages under `backend/internal/`, generated fixtures, k8s manifests, and scripts. (An older single-package layout — `internal/db/*.go`, `internal/executor/`, `internal/ws/` — used to be documented here; it no longer matches the codebase and has been removed rather than left to drift further.)

**Next.js Proxy note:** `frontend/proxy.ts` (renamed from `middleware.ts` — Next.js 16 deprecated the `middleware` convention in favor of `proxy`) is UX-only — it redirects unauthenticated browsers to prevent a flash of protected content. It is NOT a security boundary. All role and permission enforcement happens in Go middleware (`internal/auth`, `internal/authz`).

---

## Environment Variables

The full reference lives in [README.md](../README.md)'s "Environment Variables" section (database, Redis, JWT/session, OAuth, email, server, frontend) and [auth.md](auth.md)'s (auth-specific TTLs and secrets). Variables below are infra-specific and not covered there:

```env
# LLM
LLM_PROVIDER=anthropic               # anthropic | gemini | noop — see kit llm
LLM_API_KEY=
LLM_MODEL_SMART=                     # revision plans, course outlines, roadmaps
LLM_MODEL_CHEAP=                     # quizzes, flashcards, error hints
LLM_RATE_LIMIT_PER_HOUR=10           # per user

# Code Execution — Piston takes priority when both are set
# Self-host Piston: https://github.com/engineer-man/piston
PISTON_URL=http://localhost:2000     # Optional — Piston self-hosted instance (preferred)
PISTON_TIMEOUT=30s                   # Optional — default 30s
JUDGE0_URL=                          # Optional — Judge0 CE endpoint (fallback)
JUDGE0_TOKEN=                        # Optional — X-Auth-Token for Judge0 cloud
JUDGE0_TIMEOUT=30s                   # Optional — default 30s
ANTICHEAT_SIMILARITY_THRESHOLD=0.9   # Optional — code-similarity flag threshold (0,1], default 0.9

# Payments (optional) — Stripe and Razorpay can both be configured at once;
# payments.Registry (internal/payments/registry.go) registers whichever have
# a secret key set. PAYMENTS_DEFAULT_PROVIDER picks which one a checkout uses
# when the request doesn't name one explicitly (empty = whichever registers
# first). Falls back to a local stub provider when neither is configured, but
# only outside production. Each gateway's webhook secret is required the
# moment its secret key is set (fatal at startup otherwise).
STRIPE_SECRET_KEY=                  # sk_test_... / sk_live_...
STRIPE_PUBLISHABLE_KEY=
STRIPE_WEBHOOK_SECRET=              # whsec_...
RAZORPAY_KEY_ID=                    # rzp_test_... / rzp_live_...
RAZORPAY_KEY_SECRET=
RAZORPAY_WEBHOOK_SECRET=
PAYMENTS_DEFAULT_PROVIDER=          # stripe | razorpay
PAYMENTS_CURRENCY=INR               # single platform currency for all course prices (default INR).
                                    # Served to the frontend by GET /api/public/payments/config
                                    # (never mirrored into a NEXT_PUBLIC_ build var) — every
                                    # *_cents amount the API returns is in this currency's
                                    # smallest unit, and lib/money.ts formats it via Intl.
COUPON_RATE_LIMIT_MAX=10            # coupon-code attempts per user per window
COUPON_RATE_LIMIT_WINDOW=1m

# Lab sandbox runtime
LABS_RUNTIME=docker                  # docker | kubernetes
LABS_K8S_NAMESPACE=mindforge-labs    # kubernetes runtime only
LABS_WARM_POOL_GLOBAL_MAX=20         # total warm containers allowed across all images (0 disables warming)
# LABS_WARM_POOL_OVERRIDES pins or disables the warm pool for a specific
# image, overriding the automatic Little's Law sizing. The pool is shared
# platform infrastructure, so this is the ONLY way to set mode/size — there
# is deliberately no per-org write endpoint (see docs/labs.md). Format:
# comma-separated image=mode[:size], where mode is auto | fixed | off, and
# size is required for "fixed" (0..20). The image may contain its own ":"
# tag — the FIRST "=" separates image from mode. Unset = every image sizes
# automatically, which is the intended steady state. An unparseable value is
# fatal at boot rather than silently ignored.
# e.g. LABS_WARM_POOL_OVERRIDES=mindforge/lab-k8s:1.31=fixed:3,mindforge/lab-docker:27=off
LABS_WARM_POOL_OVERRIDES=
# LABS_IMAGE_PROFILES maps a lab environment image to a named ImageProfile
# (see internal/labs/profile.go) from the small in-code catalog built in
# internal/labs/profile_catalog.go: "nested-docker" (Docker-in-Docker labs,
# see docs/labs.md "Nested Docker labs"), "debug-ide" (2 CPU, 2048 MB) and
# "cpu-burst" (2 CPU, default memory). Comma-separated image:profileName
# pairs; the image itself may contain its own ":" tag — only the LAST colon
# in each entry separates the profile name. Empty/unset = no image is
# classified, every lab runs the platform's normal unelevated container.
LABS_IMAGE_PROFILES=mindforge/lab-docker:27:nested-docker,mindforge/lab-k8s:1.31:nested-docker
LABS_NESTED_DOCKER_RUNTIME=          # Optional — "sysbox-runc" switches the "nested-docker" profile's Docker mechanism (default: scoped rootless-dind)
LABS_NESTED_DOCKER_RUNTIME_CLASS=    # Kubernetes only — RuntimeClassName (e.g. "sysbox-runc"/"kata-containers") REQUIRED for any image mapped to "nested-docker" under LABS_RUNTIME=kubernetes
# Lab host / lab agent (production Docker runtime). The app host holds NO Docker
# socket: when LABS_AGENT_URL is set the backend talks to backend/cmd/labagent on
# the separate lab host over mTLS (docker-compose.labhost.yml). Unset = the
# backend shells out to the local Docker daemon (local dev compose only).
LABS_AGENT_URL=                      # https://<lab-host-private-ip>:8443 — selects the agent runtime
LABS_AGENT_CA_FILE=                  # CA that signed the agent's server cert (required with LABS_AGENT_URL)
LABS_AGENT_CERT_FILE=                # backend's client cert (required with LABS_AGENT_URL)
LABS_AGENT_KEY_FILE=                 # backend's client key (required with LABS_AGENT_URL)
LABPROXY_UPSTREAM=                   # Caddy only — labproxy host:port on the lab host (default labproxy:8081)
LABS_NETWORK_PER_SESSION=true        # default true: one Docker network per session (no sibling reachability)
LABS_NETWORK_INTERNAL=false          # true = per-session networks with no egress at all (breaks pip/npm installs)
LABS_STORAGE_QUOTA_ENABLED=true      # default true. Needs overlay2 on XFS with pquota: without it the agent refuses to start and a direct-Docker lab fails to start. Set false only on a dev machine (Docker Desktop)
LABS_POD_UNSCHEDULABLE_GRACE=60s     # kubernetes only: a validation Pod Unschedulable this long fails fast (job defers, no retry spent)
# Lab-authoring build pipeline (docs/debug-labs.md "Capacity, retries and stuck builds")
LAB_BUILDS_PER_USER_DAY=10           # builds an instructor may start per rolling day
LAB_VERIFY_PARALLEL_PER_ORG=2        # verification sandboxes per org across all workers (keep < LABS_CLEANROOM_MAX_CONCURRENT)
LAB_BUILD_VALIDATE_PODS_MAX=2        # validation sandboxes (render + verify runs + runtime probes) across ALL workers/orgs;
                                     # size to the lab node pool's spare CPU (each pod is limited to 1 CPU / 512Mi; requests: LABS_VALIDATION_*_REQUEST_PCT).
                                     # Also the max running lab.recipe_build / lab.recipe_verify jobs per handler.
LAB_BUILD_DEADLINE=6h                # a build still waiting for sandbox capacity this long after queueing fails as infra (the author can build again)
# Lab agent process (backend/cmd/labagent, lab host only). It also reads
# LABS_IMAGE_PROFILES, LABS_NESTED_DOCKER_RUNTIME, LABS_PIDS_LIMIT,
# LABS_NETWORK_PER_SESSION, LABS_NETWORK_INTERNAL, LABS_PROXY_CONTAINER and
# LABS_STORAGE_QUOTA_ENABLED with the meanings above.
LABAGENT_LISTEN_ADDR=:8443           # bind to the private interface via compose port mapping
LABAGENT_TLS_CERT_FILE=              # server cert
LABAGENT_TLS_KEY_FILE=               # server key
LABAGENT_CLIENT_CA_FILE=             # CA that must have signed the backend's client cert (mTLS, required)
LABAGENT_ALLOWED_IMAGES=             # comma-separated exact image names the agent will start; anything else is a 400
# LABS_IMAGE_REGISTRY (Kubernetes runtime only) — prepended as "<registry>/<image>"
# when the Kubernetes runtime pulls a lab image; classification against
# LABS_IMAGE_PROFILES always happens on the bare name first. Empty (default) =
# images pulled bare, must already be present wherever the runtime pulls from.
# See ENV_VARS.md and docs/local-k3s-dev.md.
LABS_IMAGE_REGISTRY=
# Clean-room grader sandboxes one backend process runs at once (student Checks
# + build verification). Default 4; use 2 on a 4-CPU node. Keep
# LAB_VERIFY_PARALLEL_PER_ORG below it or builds starve student Checks.
LABS_CLEANROOM_MAX_CONCURRENT=4
# Kubernetes only: validation/clean-room Pods REQUEST this % of their limits
# (limits unchanged: 1 CPU / 512Mi standard, 2 CPU / 2Gi debug-ide). Below 100
# the Pod is Burstable, not Guaranteed: it schedules on a small node, may burst
# to its limit when the node has room, and is evicted before Guaranteed Pods
# under node memory pressure (a grade or verify run then fails as an infra
# error and is retried). Student session and warm Pods always request == limit.
# Nothing else in the code or manifests (no LimitRange/ResourceQuota on
# mindforge-labs) assumes requests == limits.
LABS_VALIDATION_CPU_REQUEST_PCT=25
LABS_VALIDATION_MEMORY_REQUEST_PCT=50

# labproxy live preview — preview subdomains are p<port>-<sessionID>.<this>
# (see backend/cmd/labproxy/host.go), one origin per port+session instead of
# the old single shared preview origin. A wildcard cert only covers one
# dynamic DNS label ("*.domain", never "*.*.domain"), which is why the port
# and session are packed into a single label instead of two path/subdomain
# segments — and a wildcard cert needs DNS-01 issuance, since HTTP-01 can't
# prove control of a wildcard name. Required; dev uses "localhost" (see
# docker-compose.dev.yml/Caddyfile.dev — *.localhost needs no DNS-01 at all).
LABPROXY_PREVIEW_DOMAIN=labs.yourdomain.com   # Required; dev uses "localhost". Must be a subdomain of DOMAIN (SameSite=Lax).
# Compose/Caddy only — Kubernetes deploys use cert-manager's DNS-01
# ClusterIssuer instead (see k8s/base/certificate-preview.yaml) and ignore
# both vars below entirely.
CADDY_DNS_PROVIDER=cloudflare                 # Required (compose only) — caddy-dns module name, see Dockerfile.caddy
CADDY_DNS_API_TOKEN=                          # Required (compose only) — zone-edit token for CADDY_DNS_PROVIDER
CLOUDFLARE_TUNNEL_TOKEN=                       # Required (compose only) — Cloudflare Tunnel connector token; hostnames {DOMAIN} and *.{LABPROXY_PREVIEW_DOMAIN} -> https://caddy:443, Origin Server Name = DOMAIN
```

### Lab proxy isolation (audit C4)

labproxy runs on the lab network and must not be able to forge login tokens or read the app DB:

- `LAB_TOKEN_SECRET` (backend + labproxy, min 32 bytes) signs lab ws-tokens and derives the per-session ttyd/IDE credentials. The backend refuses to start if it is empty or equal to `JWT_SECRET`. labproxy never receives `JWT_SECRET` (`LABPROXY_JWT_SECRET` is gone).
- `LABPROXY_DB_URL` must use the `labproxy` role created (NOLOGIN) by `001_baseline.sql` (end of file): `SELECT` on `lab_sessions`, `lab_definitions`, `lab_build_variants` and `UPDATE(last_active_at)` on `lab_sessions` only. Enable it once per environment, out of band:
  `ALTER ROLE labproxy LOGIN PASSWORD '<value from secrets store>';` then set `LABPROXY_DB_URL=postgres://labproxy:<password>@<host>/<db>` (compose prod: `LABPROXY_DB_PASSWORD`).
- `LABS_SNIPPET_DAILY_LIMIT` (backend, default 200) caps `POST /api/labs/run` executions per user per rolling 24h (Redis, 429 when exceeded).
- `LABS_FREE_POOL_MAX_CONCURRENT` (backend, default 30, 0 = off) caps concurrent hosted lab sessions started by free-tier individuals; a new start past the cap gets 429 `lab_capacity_reached` + `Retry-After: 60` and the UI queues and retries. A free user resuming their own session is never blocked.
- `LABS_HOST_MONTHLY_COST_PAISE` (backend, default 0) is the fixed monthly lab-host cost; `/platform/lab-economics` (super_admin) divides it by `container_seconds` for cost per lab-hour and per learner.
- `lab.monitor_resources` (every minute) samples `docker stats` CPU per running session via the lab agent (`GET /v1/containers/{id}/stats`). 90%+ CPU with no student activity for 3 min, 5 ticks in a row, sets the session `terminated_abuse` / `cpu_abuse`, writes `lab_abuse_flags`, and kills the container. Kubernetes runtime has no CPU source and is skipped.
- Idle paused sessions are reaped after 30 minutes (`labs.IdleReapMinutes`).
- Heartbeats: labproxy and the API write `last_active_at` activity as one Redis `ZADD` (`lab:heartbeats`, package `internal/labheartbeat`), with a direct Postgres write only if Redis fails. `lab.expire_sessions` and `lab.monitor_resources` flush it to `lab_sessions.last_active_at` each minute, so `last_active_at` lags real activity by up to ~1 min.
- `/platform/lab-economics` also shows p95 lab start time (`lab_sessions.running_at - started_at`) and free-pool queue wait (first `lab_capacity_rejections` row to the start that succeeded).
- Per-user terminal cap (5) is global across labproxy replicas via the Redis semaphore (`labproxy:conns:<user>` leases, 30s TTL, auto-renewed).

---

### Platform lab artifacts (CI labsets)

Platform debug labs are verified in CI and imported on deploy, never built in the app (docs/debug-labs.md "Platform labs: CI artifacts").

- **Binary:** the backend image ships `/app/coursegen` next to `/app/server`; `kubectl exec -i deploy/backend -- /app/coursegen blocks import --expect-runtime-id ID -` imports with the pod's own `DATABASE_URL` / `MINIO_*`.
- **Verify:** by hand with `scripts/ci-lab-artifacts.sh` ([release.md](release.md), "Labs and course content"; needs Docker; `LAB_VERIFY_PARALLEL` defaults to 1). Verify cache: `~/.cache/mindforge-lab-verify`. Only `lab-reports/` may be shared.
- **Script:** `scripts/import-lab-artifacts.sh --target k8s|local [--partial] [--from-cache CACHE] DIR`; env `LAB_IMAGE` (override the image the runtime stamp is read from), `NAMESPACE` (default `mindforge`).
- **Secret:** a labset holds graders and fix/cheat overlays. Never archive, publish or upload it anywhere but the private bucket (the importer does that).

## AI Usage Rules

**AI is called ONCE per artifact. Stored forever. Never auto-regenerated.**

| Action | AI Called? | Model Tier | Stored In |
|---|---|---|---|
| Generate revision plan | Yes | Smart | `revision_plans` |
| Generate module quiz | Yes | Cheap | `quizzes` |
| Generate flashcards | Yes | Cheap | `cards` |
| Generate course outline (instructor) | Yes | Smart | stored with course |
| Explain a coding error (on demand) | Yes | Cheap | Not stored |
| Student opens lesson | No | — | Served from DB |
| Student opens quiz again | No | — | Served from DB |
| Any anonymous attempt | No | — | Cost control |

Provider swap without code changes: change `LLM_PROVIDER` + keys. The `llm.go` interface abstracts both OpenAI-compat and Anthropic.

Spaced repetition (SM-2): pure math — no AI.

---

## Rate Limiting

**Implementation:** `internal/middleware/ratelimit.go`

**Strategy:** Sliding window per client IP per URL path.

| Layer | When active | Accounting |
|---|---|---|
| Redis sorted set (primary) | Redis reachable | Global across all replicas |
| In-process sliding window (fallback) | Redis unreachable | Per-replica — still limits, doesn't bypass |

**Why sliding window over fixed window:**
- Fixed window allows 2× burst at the window boundary (attack sends `max` requests at end of window, then `max` more at the start of the next)
- Sliding window counts requests in the trailing `window` duration — no boundary exploitation

**Why Lua script:**
- `INCR` + `EXPIRE` are two separate commands — if `EXPIRE` fails, the key has no TTL and becomes a permanent counter
- The Lua script runs `ZREMRANGEBYSCORE` + `ZCARD` + `ZADD` + `PEXPIRE` atomically

**Response headers on 429:**
- `Retry-After: <seconds>` — tells clients when they can retry

**Current limits** (configured via env):
- `AUTH_RATE_LIMIT_MAX` — max requests per window on `/api/auth/*` (default 10)
- `MFA_FAIL_MAX` — wrong 2FA codes per account per 24h before MFA verify is refused and challenges invalidated (default 10)
- `AUTH_RATE_LIMIT_WINDOW` — window duration (default 1m)
- `PUBLIC_RATE_LIMIT_MAX` / `PUBLIC_RATE_LIMIT_WINDOW` — per-IP budget on unauthenticated routes (`/oauth/*`, `/mcp`, `/api/p/`, `/api/public/`, `/api/certificates/`, `/api/invitations/`, the ICS feed) (default 120 / 1m)
- `OAUTH_REGISTER_RATE_LIMIT_MAX` / `_WINDOW` — dynamic client registration `/oauth/register` (default 10 / 1h)
- `USER_RATE_LIMIT_MAX` / `USER_RATE_LIMIT_WINDOW` — per-user budget on every authenticated route (default 600 / 1m)
- `LLM_USER_MAX_PER_HOUR` / `LLM_USER_MAX_PER_DAY` — per-user LLM call caps, enforced by `ai.QuotaProvider` wrapping the provider so every AI feature shares one budget; exceeding it returns `429` (default 60 / 300)
- `LLM_GLOBAL_DAILY_BUDGET_USD` — estimated AI spend allowed per UTC day across all organisations (default 0 = off). Calls made without an organisation are counted but not stopped
- `COUPON_RATE_LIMIT_MAX` / `COUPON_RATE_LIMIT_WINDOW` — coupon-code attempts on
  `/coupon/preview` and `/checkout` (default 10 / 1m). Keyed **per user**, not per IP:
  browser-facing calls all arrive from the Next.js server on one address, so an IP-keyed
  limit would let one attacker exhaust the budget for the entire user base.
- `ANALYTICS_RATE_LIMIT_MAX` / `ANALYTICS_RATE_LIMIT_WINDOW` — per-user budget on the analytics endpoints (default 60 / 1m); the queries aggregate a whole course's enrollment.

---

## Data Retention

The `retention.purge` job (`internal/jobs/handlers/retention_purge.go`, DPDP s.8(7)) deletes old rows, each class in its own transaction so one failure does not block the others. A window of `0` disables that class.

| Class | Env | Default |
|---|---|---|
| Audit logs (non-MCP) | `RETENTION_AUDIT_DAYS` | 730 |
| MCP action log | `RETENTION_MCP_ACTION_DAYS` | 180 |
| `auth_events` | `RETENTION_AUTH_EVENTS_DAYS` | 365 |
| Assessment `attempt_events` (proctoring) | `RETENTION_ATTEMPT_EVENTS_DAYS` | 730 |
| `xp_events` | `RETENTION_XP_EVENTS_DAYS` | 730 |
| Lab AI interactions | `RETENTION_LAB_AI_DAYS` | 180 |
| `ai_usage_events` (raw per-call AI usage) | `RETENTION_AI_USAGE_RAW_DAYS` | 30 |
| `ai_usage_daily` (daily rollup) | `RETENTION_AI_USAGE_DAILY_DAYS` | 730 |
| Public-test candidate name/email/phone (nulled, attempt kept) | `RETENTION_PUBLIC_CANDIDATES_DAYS` | 180 |
| Revoked / refresh-expired `mcp_connections` | `RETENTION_MCP_CONNECTION_DAYS` | 90 |
| Expired MCP auth codes and access tokens | fixed: past `expires_at` | - |

Audit trails default to at least the 180-day CERT-In log minimum.

## Object storage lifecycle (Backblaze B2)

Uploads use S3 POST policies (`/api/upload/*`), so abandoned or orphaned objects accumulate unless the bucket expires them. There is no IaC in this repo; apply once per bucket (B2 console > Bucket Settings > Lifecycle Settings, or `b2 bucket update --lifecycle-rules`):

```json
[
  {"fileNamePrefix": "", "daysFromUploadingToHiding": null, "daysFromHidingToDeleting": 1},
  {"fileNamePrefix": "tmp/", "daysFromUploadingToHiding": 2, "daysFromHidingToDeleting": 1}
]
```

- Incomplete multipart/large-file uploads: B2 keeps unfinished large files (and bills for their parts) until they are cancelled; add a lifecycle rule that aborts them (S3 API: `AbortIncompleteMultipartUpload` with `DaysAfterInitiation: 2`) so half-finished uploads stop billing.
- Hidden (deleted/overwritten) versions are purged 1 day after hiding (first rule), so deletes by the app actually free space.
- Orphans: objects uploaded but never attached to a row (staging prefix `tmp/` if used) expire after 2 days. Durable prefixes (`courses/`, `captures/`, `certificates/`) must never get an upload-age expiry rule: only the hide-then-delete rule applies to them.

## Payment reversals

Gateway refund and dispute events (`charge.refunded`, `charge.dispute.created`, Razorpay `refund.processed` and `payment.dispute.created`) reverse a purchase. Course purchases revoke the enrollment and release the coupon redemption. Credit-pack purchases claw back unspent credits through a `purchase_reversal` ledger entry capped at the current balance (the ledger never goes negative); credits already spent are the shortfall, recorded in the ledger note and `purchases.granted.reversal_shortfall`. Both are idempotent (guarded status transition) and set `purchases.status='refunded'`. Admin refunds first persist `status='refunding'` before calling the gateway, so a crash mid-way leaves a retryable row instead of a refunded charge marked `completed`. Pack refund: `POST /api/session-booking/purchases/{purchaseID}/refund` (`payments.manage_refunds`). A webhook that fails internally answers non-2xx and keeps the event unprocessed so the gateway's redelivery re-runs it; `ReconcilePayments` alerts on anything still pending or unprocessed past `PAYMENT_RECONCILE_STALE_MINUTES`.

---

## Type Sync (Go → TypeScript)

Keep frontend types in sync with backend Go structs. Prevents drift without manual duplication.

**Tool:** `tygo` — reads Go source, outputs TypeScript interfaces.

**Config:** `backend/tygo.yaml` — covers 7 packages: assessment, courses, practice, profile, srs, orgs, authz.

**Output:** `frontend/types/generated/*.ts` — each file has a `// Code generated` header.

**Run:**
```bash
./scripts/gen-types.sh     # installs tygo if missing, generates all types
```

Re-run whenever you add or change a Go model that the frontend needs. Generated files are committed to the repo.

---

## Outbound SSRF guard

Every outbound call to a URL a user or admin supplied (link captures, self-hosted GitLab, LeetCode, CAPTCHA
verify) goes through kit's `netguard.NewHTTPClient`: http/https only, each resolved IP checked against the
denylist and then dialled directly (no re-resolution), redirects capped, https→http refused, every hop
re-checked. The denied ranges and the reasons are in kit's `docs/platform.md#netguard`.

---

## Observability

Structured logging is `log/slog` throughout (no separate setup — every package logs directly).

Metrics are Prometheus (`internal/metrics`):

- `GET /metrics` on the backend — request counters/latency histograms (by method + chi route pattern, not raw path, so per-user IDs don't blow up cardinality) and job counters/latency histograms (by handler + final status), fed from `internal/jobs`' worker pool.
- Protected by `METRICS_TOKEN`: Prometheus must send it as `Authorization: Bearer <token>`. With the token unset, `/metrics` is open only in local development and answers `404` everywhere else (kit `middleware.RequireBearer`), so a missing secret can never expose it. Not proxied by Caddy (only `/api/*` is — see `Caddyfile`).
- `prometheus.yml` + the `prometheus` service in `docker-compose.dev.yml`/`docker-compose.prod.yml` scrape it on a 15s interval. No published port by default (same pattern as `adminer`) — use `docker compose port prometheus 9090` for a temporary local tunnel.

Dashboards are Grafana (`grafana` service in both compose files), provisioned automatically from `grafana/provisioning/` (Prometheus datasource) and `grafana/dashboards/mindforge-overview.json` (request rate/latency/5xx, job run rate by handler+status, job duration p95) — no manual setup needed after `compose up`. Also no published port; tunnel the same way as Prometheus. Dev login is `admin`/`admin`; prod reads the password from `GRAFANA_ADMIN_PASSWORD` (see `ENV_VARS.md`).

Alert rules and alert mail on k3s: [runbooks/alerts.md](runbooks/alerts.md). The compose stack has dashboards only.

No distributed tracing — this is a single Go monolith, not multiple services calling each other, so span-level tracing has little payoff today. Revisit if the architecture actually splits into separate services.

---

## Payments

```
POST /api/courses/:id/enroll             free courses only — immediate enrollment, 402 if paid
POST /api/courses/:id/checkout           paid courses — creates a pending course_purchases row,
                                          opens a checkout with the requested (or default) gateway,
                                          returns a redirect URL (Stripe) or client params (Razorpay)
GET  /api/courses/:id/purchase-status    polled by the frontend return page — reflects the
                                          webhook-confirmed status, never the redirect itself
POST /api/courses/:id/coupon/preview     read-only discount preview for a coupon code
POST /api/payments/webhooks/:provider    public route, gateway-signed — the only path that ever
                                          transitions a purchase to 'completed' and enrolls the student
```

Coupons: `GET/POST /api/coupons`, `GET/PATCH/DELETE /api/coupons/:id`, gated by the
`payments.manage_coupons` permission (see [rbac.md](rbac.md)).

Regional (PPP) pricing: `GET/PUT /api/org/regional-pricing`, gated by
`payments.manage_regional_pricing`; checkout picks the larger of the regional
discount and a coupon, never both. See [regional-pricing.md](regional-pricing.md).

Access to paid course content is enforced independently of all this —
`courses.GetModuleContent` blocks non-enrolled users regardless of purchase
status, so a webhook that never arrives simply means "never enrolled," not an
access-control gap.

See [courses.md](courses.md) for the `course_purchases`/`coupons`/
`coupon_redemptions`/`payment_events` table schemas and the full
checkout → webhook → enrollment flow.

## Self-host host-root hardening (audit H-10)

`docker-compose.prod.yml`:

- The backend image runs as non-root (`USER 10001`) and no longer mounts `/var/run/docker.sock`. It reaches Docker through the `docker-proxy` service (tecnativa/docker-socket-proxy) over the internal-only `mindforge_dockerapi` network (`DOCKER_HOST=tcp://docker-proxy:2375`), with only the CONTAINERS, EXEC, NETWORKS, IMAGES and POST API groups enabled.
- **Residual risk (not solved):** the proxy filters by API path/method, not request body. A compromised backend can still call `containers/create` with `Privileged` or host bind mounts, which is host root. This reduces the surface (no volumes/swarm/secrets/build/info APIs) but is not a boundary; the real fix is running labs on a separate runner host or the Kubernetes runtime (`LABS_RUNTIME=kubernetes`).
- **Piston stays `privileged: true` under Compose.** Its isolate sandbox needs cgroup/namespace/mount privileges. On Kubernetes the chart can run it under sysbox instead ([labs.md](labs.md), "Piston sandbox"). Mitigation applied: Piston is on its own `mindforge_piston` network shared only with the backend, so it has no network path to Postgres, Redis or MinIO.
- `docker-compose.dev.yml` still mounts the socket into the backend (dev only; not changed).
- New env: `LABS_PIDS_LIMIT`, `LABS_NETWORK_PER_SESSION`, `LABS_NETWORK_INTERNAL`, `LABS_PROXY_CONTAINER`, `MAX_BODY_BYTES` (default 8 MiB cap on non-multipart bodies), `LABPROXY_ALLOWED_ORIGINS` (required by labproxy).
- `POST /api/upload/course-asset` now returns `upload_url` plus `upload_fields` (S3 POST policy: pinned key, content type, 1..2 GiB); clients must POST multipart form with those fields then a `file` part last. No frontend code called it.


## Logs survive deploys (Loki)

`kubectl logs` only reads the live pod, so a deploy used to erase the old pod's logs. `scripts/setup-monitoring.sh` runs from every deploy path (`deploy-by-hand.sh`, `deploy-ideapad.sh` when a monitoring file changed, `deploy-remote-k3s.sh`; idempotent, failures never block a deploy). It installs kube-prometheus-stack only when absent, then Loki + Alloy into namespace `logging`, and registers Loki in Grafana (config in `k8s/local-cluster-setup/monitoring/`). Retention is 7 days on a 10Gi PVC. Query in Grafana > Explore, e.g. `{namespace="mindforge", app="backend"} |= "/mcp"`.

postgres, redis and minio roll only on a Secret change (`mindforge.secretRollAnnotations`); the per-build ConfigMap checksum no longer restarts them.
