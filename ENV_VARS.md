# Environment Variables

Full rationale for every variable across the project's `.env*` files. The files
themselves only carry the variable, a Required/Optional tag, and its default —
the "why" lives here so the `.env*` files stay short and scannable.

The complete list, generated from the code with secrets marked, is [docs/index/env.md](docs/index/env.md).

## Files

| File | Read by | Committed? |
|---|---|---|
| `.env` | `docker-compose.dev.yml` | No (gitignored) |
| `.env.example` | — template for `.env` | Yes |
| `.env.prod.example` | — template for `.env.prod`, used by `docker-compose.prod.yml` | Yes |
| `backend/.env` | Go server run outside Docker | No (gitignored) |
| `backend/.env.example` | — template for `backend/.env` | Yes |
| `frontend/.env.local` | Next.js dev server / frontend container | No (gitignored) |
| `frontend/.env.example` | — template for `frontend/.env.local` | Yes |

`backend/.env.example` is a subset of the root `.env.example` — just the vars
the Go server itself reads, for running it standalone outside docker-compose.
The root file is the authoritative full reference.

---

## Database

Pool size, connection lifetime, idle time and statement timeout are pgx query parameters on `DATABASE_URL`
(`pool_max_conns`, `pool_min_conns`, `pool_max_conn_lifetime`, `pool_max_conn_idle_time`, `statement_timeout`).
The defaults and the connection budget are in [docs/database-scaling.md](docs/database-scaling.md).

Dev uses one Postgres for every entry point (docker-compose backend/labproxy,
native `go run`, `scripts/start-minimal.bat`): a Neon instance, set once as
`DATABASE_URL` in the root `.env` (compose interpolation) and mirrored in
`backend/.env` (native/godotenv runs) — the two copies must match. The local
`postgres`/`mindforge_pg_dev` container in `docker-compose.dev.yml` still
exists but nothing depends on it anymore; it starts only via `adminer`'s own
dependency, for manual poking, and holds no app data of record. `POSTGRES_*`
still seeds that dormant container's credentials. In prod, Postgres runs
inside Docker with no external port exposure (unrelated to the dev Neon setup
above).

## Redis

Same story as Postgres above: dev uses one Redis (Upstash, `rediss://`) for
every entry point, set once as `REDIS_URL` in the root `.env` and mirrored in
`backend/.env`. The local `redis`/`mindforge_redis_dev` container has zero
dependents left and no longer auto-starts — fully dormant unless started
explicitly. In production, `REDIS_PASSWORD` sets `--requirepass` on a
self-hosted Redis and must be embedded into `REDIS_URL` as
`redis://:<REDIS_PASSWORD>@host:6379/0` (unrelated to the dev Upstash setup).

## Code Execution (Piston / Judge0)

Optional — coding-question auto-grading. Piston takes priority when both
`PISTON_URL` and `JUDGE0_URL` are set; Judge0 is the fallback. When neither is
set, coding answers are left pending for manual grading (MCQ auto-grading is
unaffected). Self-host: [Piston](https://github.com/engineer-man/piston), or a
self-hosted Judge0 CE.

## JWT / Session

`JWT_SECRET`, `COOKIE_SECRET`, `ENCRYPTION_KEY`, `PRESENCE_ID_SECRET` must each be at least 32 bytes
of random data — generate with `openssl rand -hex 32`. In production all three
must additionally differ from the dev values. `ENCRYPTION_KEY` must be exactly
32 bytes (AES-256-GCM). Token lifetimes use Go duration format (`15m`, `1h`,
`720h`).

`PRESENCE_ID_SECRET` signs the anonymous ids handed to guests of public pages
(community stats). It has no default and the server exits at boot without it.

`DIGEST_UNSUBSCRIBE_SECRET` (>= 32 bytes, no default, required at boot; scripts/deploy-k8s.sh generates it on the first deploy and keeps the live value after) signs the one-click
unsubscribe links in daily learning digest emails. The link is built on `BACKEND_URL`, which
must be the publicly reachable backend address. Keep the value stable: rotating it invalidates
every link already emailed.

`VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_SUBJECT` (optional, all three or none) turn on
web push notifications. Keys are the unpadded base64url P-256 pair (generate once with
`npx web-push generate-vapid-keys`); the subject is `mailto:` or `https://` contact for push
services. Unset: push is off, the preferences page hides the push column, and in-app and
email delivery are unchanged. Keep the pair stable: rotating it orphans every browser
subscription until the user turns push on again.
`PUBLIC_MCP_RATE_LIMIT_MAX` (default 600 per `PUBLIC_RATE_LIMIT_WINDOW`) is the
per-IP budget of the no-sign-in `/mcp/public` endpoint.

`REFRESH_REUSE_GRACE` (default `30s`): a refresh token rotated less than this
long ago and presented again is treated as a multi-tab race, not theft — the
caller gets the same successor refresh token the first rotation issued (it is
derived as HMAC(COOKIE_SECRET, parent)) plus a fresh access token, and the
family stays alive. If that successor is already gone (logged out, revoked,
rotated on) the replay is refused without revoking anything. Past the window
reuse revokes the whole token family (all sessions). Raise it if slow clients
or throttled background tabs hit "Session reuse detected"; keep it short, since
it is also the window in which a stolen rotated token is still honoured.

## Tenant

`DEFAULT_ORG_ID` is the org self-registered users are assigned to — seeded in
the schema baseline (`backend/db/migrations/001_baseline.sql`). Do not change this UUID unless you reseed.

## OAuth

Create OAuth apps at the [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
and [GitHub Developer Settings](https://github.com/settings/developers). Leave
a provider's client ID/secret blank to disable it. Callback URLs must be
registered exactly:
- Dev: `http://localhost:3000/api/auth/{google,github}/callback`
- Prod: `https://<domain>/api/auth/{google,github}/callback`

`FRONTEND_URL` is the redirect target after the OAuth callback, and also
derives the WebAuthn RPID/RPOrigin (see the dev-tunnel note below).

## Email (SMTP)

Dev: use [Mailpit](https://github.com/axllent/mailpit)
(`docker run -p 1025:1025 -p 8025:8025 axllent/mailpit`, then
`SMTP_HOST=localhost SMTP_PORT=1025`) or Mailtrap. Prod: use a transactional
provider (Postmark, Resend, SendGrid, SES) — e.g. Postmark is
`SMTP_HOST=smtp.postmarkapp.com SMTP_PORT=587`. `EMAIL_FROM` must be verified
with the provider in prod.

`DEV_EMAIL_ALLOWLIST` (backend only) is a comma-separated list of recipients
that get real email even when `ENV=development`; every other address just
logs to stdout (`DEV EMAIL: ...`).

Delivery log (backend): every `email.send` job writes an `email_log` row (see
/platform/email). `BREVO_WEBHOOK_SECRET` authenticates Brevo's delivery webhooks
at `POST /api/webhooks/email/brevo`; in Brevo's transactional webhook settings
add the header `Authorization: Bearer <secret>` and subscribe to delivered,
hard/soft bounce, blocked, invalid and spam events. Unset, the endpoint answers
503 and the log stays at "sent" (bounces are then not detected). SMTP sends have
no provider webhooks, so those rows never advance past "sent".

Analytics (backend, optional): with `POSTHOG_API_KEY` set, the first time a
person sees an experiment is also sent to PostHog at `POSTHOG_HOST` (default
`https://eu.i.posthog.com`). The event holds a keyed hash instead of the user id
and no name or email. Unset, nothing is sent; results on /platform/experiments
work either way.

Resilience knobs (backend): `EMAIL_BREAKER_THRESHOLD` (5) / `EMAIL_BREAKER_COOLDOWN` (2m)
pause all sends after that many consecutive transient/throttle failures (state in Redis,
per-process if Redis is down); `EMAIL_THROTTLE_BACKOFF` (5m) is the minimum re-queue delay
after a provider 4xx/429; `EMAIL_ORG_MAX_PER_MINUTE` (60) / `EMAIL_ORG_MAX_PER_DAY` (2000)
cap per-org sends, overridable per org via `org_settings.jobs` keys `email_max_per_minute`
/ `email_max_per_day`; `INVITE_SEND_DELAY` (200ms) paces sends inside an `invite.bulk` chunk.

## Server

`ENV` must be `development`, `staging`, or `production` — `production` enables
the Secure cookie flag and strict logging.

### Client IP (backend and frontend)

Sign-in records, active sessions, org IP allowlists and per-IP rate limits all need the browser's address,
not the address of the proxy in front of the app.

| Variable | Default | Meaning |
|---|---|---|
| `TRUSTED_PROXY_CIDRS` | `127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16` | Backend: peers whose `X-Forwarded-For` / `X-Real-IP` are believed. Any other peer's headers are ignored. The default trusts all private ranges, so in a cluster set it to the ingress/proxy Pod CIDR; lab Pods cannot reach the backend (labs NetworkPolicy denies RFC1918 egress) |
| `TRUSTED_CLIENT_IP_HEADER` | unset | Header the edge sets to the browser's IP, e.g. `CF-Connecting-IP` behind Cloudflare. The frontend server forwards its value (one IP literal, else ignored) to the backend as `X-Forwarded-For`; the backend also reads it on direct `/api` calls, but only from a peer in `TRUSTED_PROXY_CIDRS`. Unset = `X-Forwarded-For` only, so nothing changes and no client can choose its address through this header. Set it only where every public request passes the edge that writes it: anyone who can reach the origin directly could send their own. Production (k3s, values-ideapad.yaml): `CF-Connecting-IP` |
| `TRUSTED_COUNTRY_HEADER` | unset | Header the edge sets to the browser's two-letter country, e.g. `CF-IPCountry` behind Cloudflare. Read with the same rule as `TRUSTED_CLIENT_IP_HEADER`: the frontend server forwards it, and the backend reads it only from a peer in `TRUSTED_PROXY_CIDRS`. Used by per-course country rules. Unset = country unknown for every request. Production: `CF-IPCountry` |
| `GEO_UNKNOWN_COUNTRY_POLICY` | `closed` | `closed` refuses a course that has country rules when the country is unknown (header missing, `XX`, Tor `T1`); `open` lets the request through. Courses without rules are never affected. Any other value stops startup |

The frontend server also forwards the browser's `User-Agent` on every backend call it makes (sign-in, token refresh,
page data), so the device shown for a session is the browser, not the Node.js server.

## Frontend

`NEXT_PUBLIC_*` values are embedded in the browser bundle at build time —
never put secrets in them. `BACKEND_URL` is server-to-server only (not in the
browser bundle).

Root `.env`: the `NEXT_PUBLIC_*` vars here are docker-compose *build args* for
the frontend image (`docker-compose.dev.yml` frontend `build.args`) — they
must live here, not just in `frontend/.env.local`, since they're inlined into
the client bundle at build time. Keep them in sync with `frontend/.env.local`.
Same split in prod (`docker-compose.prod.yml`).

`frontend/.env.local`: `NEXT_PUBLIC_API_URL` is deliberately left empty for
the single-Caddy-origin dev setup — the browser calls the API same-origin
(`${API}/api/...` in `lib/client/api.ts` resolves to `/api/...`), and
`Caddyfile.dev`'s `/api/*` rule routes it to the backend. Only set it to a
real absolute origin for a tunnel/another-device setup.

`MCP_PUBLIC_URL` is the AI Connector (MCP) public URL shown on
Settings → Integrations — must match `backend/.env`'s `MCP_PUBLIC_URL`.

`NEXT_PUBLIC_MEDIA_URL` must match the backend's `MINIO_PUBLIC_ENDPOINT`.

`NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED` / `NEXT_PUBLIC_GITHUB_OAUTH_ENABLED` / `NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED` only
control social-login button visibility (enabled/disabled/grayed-out) — they
don't carry the actual client ID (not needed client-side; the button just
links to `/api/auth/<provider>`). Set to `"true"` only once the matching
`GOOGLE_CLIENT_ID`/`GITHUB_CLIENT_ID`/`LINKEDIN_CLIENT_ID` + secret are set in `backend/.env`.
The LinkedIn button is hidden, not grayed out, while its flag is off. LinkedIn needs an app with the
"Sign In with LinkedIn using OpenID Connect" product and the redirect URL `<BACKEND_URL>/api/auth/linkedin/callback`.

`ANTHROPIC_API_KEY` — server-side only, used for resume parsing (never
exposed to the browser).

## Meeting links (Google Meet / Zoom)

All four are optional. A provider without both values is not offered in
Organization settings → Integrations, and mentors add links by hand.

| Variable | Where it comes from |
|---|---|
| `GOOGLE_MEET_CLIENT_ID`, `GOOGLE_MEET_CLIENT_SECRET` | Google Cloud OAuth client (type "Web application") with the Google Calendar API enabled. Scope: `https://www.googleapis.com/auth/calendar.events` |
| `ZOOM_CLIENT_ID`, `ZOOM_CLIENT_SECRET` | Zoom Marketplace app with user-managed OAuth. Scopes: `meeting:write:meeting`, `meeting:read:meeting`, `meeting:read:list_meetings`, `meeting:update:meeting`, `meeting:delete:meeting` |

The redirect URL is the same for both: `<FRONTEND_URL>/api/meetings/callback`.
A Google app in "Testing" mode loses its refresh token after 7 days: publish it.
How it works: [docs/session-booking.md](docs/session-booking.md#meeting-links-google-meet-zoom).

## Payments (Stripe / Razorpay)

Each gateway is independently optional — `payments.Registry.FromConfig`
registers whichever has a secret key set. `PAYMENTS_DEFAULT_PROVIDER` picks
which one `StartCheckout` uses when a request doesn't name one explicitly
(empty = whichever registered first). Gateway rules by country and currency, and
the switch for selling subscriptions, are platform settings, not env vars: see
[docs/billing.md](docs/billing.md#subscriptions). When neither gateway is configured,
checkout falls back to a local stub provider — **never in production**. A
gateway's webhook secret (`STRIPE_WEBHOOK_SECRET` / `RAZORPAY_WEBHOOK_SECRET`)
is **required the moment its secret key is set** — startup fails otherwise,
since a checkout that can charge but never confirm is worse than one that's
simply absent.

No `NEXT_PUBLIC_*` key is needed: Stripe uses a hosted Checkout redirect and
Razorpay's client key flows through the checkout API response — neither
reaches the browser bundle directly.

`PAYMENTS_CURRENCY` is the single platform currency all course prices are
charged in (default USD at the root/prod level, INR in `backend/.env.example`
— a Razorpay account must have the chosen currency enabled; INR by default).
Every `*_cents` amount in the API is this currency's smallest unit (paise for
INR), matching what both gateways expect on the wire.

`COUPON_RATE_LIMIT_MAX` / `COUPON_RATE_LIMIT_WINDOW` (backend only) — coupon-
code attempts per user per window, a brute-force guard against guessable
discount codes.

## Object Storage (MinIO) — prod only

Runs inside Docker with no external port exposure — reached internally by the
backend, and by browsers via Caddy, which proxies the bucket path so
presigned URL signatures (signed against `MINIO_PUBLIC_ENDPOINT`) stay valid.
`MINIO_ACCESS_KEY`/`MINIO_SECRET_KEY` must match
`MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`. `MINIO_PUBLIC_ENDPOINT` must match
`DOMAIN` (no scheme, no port). `MINIO_BUCKET` must match the bucket path in
the Caddyfile.

Lesson videos use a second, private bucket named `<MINIO_BUCKET>-videos`; the backend creates it at startup, so the
access key must be allowed to. `VIDEO_MAX_UPLOAD_MB` (default 2048) is the largest video an author can upload. Set it
below any body limit in front of the object store: Cloudflare's Free and Pro plans stop at 100 MB.

Dev's `backend/.env` MinIO block: `MINIO_ENDPOINT` is the Docker-network
hostname the backend container uses to reach MinIO; `MINIO_PUBLIC_ENDPOINT`
is what gets baked into URLs returned to the browser and must be reachable
from the host machine. MinIO doesn't publish its own port in dev — this
points at Caddy's port-80 `/mindforge/*` proxy (`Caddyfile.dev`) instead of
`:9000` directly; the bucket name happens to match that proxy prefix.

## Labs (terminal sandbox relay / labproxy)

`labproxy` is a separate service/binary (`cmd/labproxy`). `LAB_TOKEN_SECRET`
(shared with the backend, min 32 bytes, MUST differ from `JWT_SECRET`) signs the lab
tokens labproxy verifies; labproxy never receives `JWT_SECRET`. `LABPROXY_DB_URL` uses
the least-privilege `labproxy` role (see docs/infrastructure.md). `LABS_SNIPPET_DAILY_LIMIT`
(default 200) caps `/api/labs/run` per user per day.

`LABS_GRADE_TIMEOUT` (default `4m`) is the total budget for one "Check my fix" (every grade mode plus the regression run); a check cancelled by it returns 504 `grader_timeout`, an interrupted one 503. Size it above the slowest real grader run. `HTTP_READ_HEADER_TIMEOUT` (default `15s`) bounds reading request headers only; the server deliberately has no whole-request read deadline, which would cancel any request still running at that point.

### Live app preview (`LABPROXY_PREVIEW_DOMAIN`)

`LABPROXY_PREVIEW_DOMAIN` is required and fatal-at-boot if unset (`cmd/labproxy/main.go`,
same pattern as `LABPROXY_DB_URL`/`LAB_TOKEN_SECRET`). Every previewed app port+session
gets its own real origin — `p<port>-<sessionID>.<LABPROXY_PREVIEW_DOMAIN>` — instead of
sharing one origin with a port cookie, so two ports (or two students) previewed at once no
longer fight over which one's absolute-path assets resolve; see `cmd/labproxy/host.go` and
`preview_host.go`. It must be a subdomain of the main `DOMAIN` (e.g. `labs.<DOMAIN>`) so
`SameSite=Lax` still holds for the preview redirect, and a single wildcard cert
(`*.<LABPROXY_PREVIEW_DOMAIN>`) can only ever cover one dynamic DNS label — packing port
and session into one label (`p<port>-<sessionID>`) is what makes that work; `port.sessionID.domain`
would need a cert for `*.*.domain`, which no CA issues. Dev sets this to `"localhost"`
directly in `docker-compose.dev.yml` (`*.localhost` resolves to loopback with zero config
and is treated as a secure context by every major browser, so the `__Host-`-prefixed preview
cookie still works over plain HTTP).

A wildcard cert needs DNS-01 issuance (HTTP-01 can't prove control of a wildcard name) — the
Compose/Caddy path handles this via `CADDY_DNS_PROVIDER`/`CADDY_DNS_API_TOKEN` (a custom Caddy
build, see `Dockerfile.caddy` and `Caddyfile`'s `*.{$LABPROXY_PREVIEW_DOMAIN}` block); the
Kubernetes path ignores those two vars entirely and instead expects a `letsencrypt-dns01`
`ClusterIssuer` cluster prerequisite, referenced by `k8s/base/certificate-preview.yaml`.

### Nested Docker-in-Docker (`backend/.env` dev example)

Off by default — an empty `LABS_NESTED_DOCKER_RUNTIME` means the feature
doesn't exist on that deploy. Must ALSO be in each org's
`lab_org_config.allowed_images` to actually be usable — see `docs/labs.md`
"Nested Docker labs". `config.go` reads `LABS_IMAGE_PROFILES` (not
`LABS_NESTED_DOCKER_IMAGES` — that key was never read by anything, which was
the historical reason nested-Docker labs never provisioned: every such
session silently ran with the ordinary `--cap-drop ALL`/no-new-privileges
config instead of the elevated one rootless dind needs, and always failed).

`mindforge/lab-docker-sysbox:27` can be mapped in `LABS_IMAGE_PROFILES` so the
profile exists the moment a lab environment references it, but it stays inert
unless `LABS_NESTED_DOCKER_RUNTIME=sysbox-runc` is also set on a host that
actually has sysbox-runc installed — otherwise `buildRunArgs` still emits the
rootless-dind grant for every nested-docker image regardless of which one a
course points at, which would run the sysbox image under the wrong mechanism
and fail. Docker Desktop cannot run sysbox-runc at all (see `docs/labs.md`) —
only a real Docker Engine host can.

Under `LABS_RUNTIME=kubernetes`, the equivalent knob is
`LABS_NESTED_DOCKER_RUNTIME_CLASS` — a Kubernetes `RuntimeClass` name, not a
Docker mechanism string. It must reference a `RuntimeClass` already
registered in the cluster (`kubectl get runtimeclass`) or every nested-docker
session hard-fails before a Pod is even created. See
`docs/local-k3s-dev.md` for wiring `sysbox-runc` into a local k3s cluster via
`scripts/setup-sysbox-local.sh`.

### `LABS_IMAGE_REGISTRY` (Kubernetes runtime only)

Optional. Content frontmatter and `LABS_IMAGE_PROFILES` always use bare image
names (`mindforge/lab-k8s:1.31`) so the same values work in every
environment — `LABS_IMAGE_REGISTRY` is the one per-deploy knob that decides
where the Kubernetes runtime actually pulls that name from, prepended as
`<registry>/<image>` at Pod-creation time (`runtime_kubernetes.go`,
`qualifyImage`). Classification against `LABS_IMAGE_PROFILES` always happens
on the bare name first, so profile mappings never need the registry either.

Empty (default) leaves images bare — the runtime must already have them
(e.g. imported directly into k3s's containerd via `docker save | k3s ctr
images import -`, as `scripts/setup-sysbox-local.sh` used to do ad hoc).
Set it to push+pull through a real registry instead: `scripts/push-lab-
images.sh` builds every `lab-images/*` Dockerfile and pushes to `REGISTRY`
(env var to that script — any registry: a local throwaway one for dev, or
`ghcr.io/youruser` for a real deploy), then set `LABS_IMAGE_REGISTRY` to the
same value. See `docs/local-k3s-dev.md` for the local-dev default (a
`registry:2` container at `localhost:5000`, with k3s's containerd configured
to trust it as plain HTTP).

### Clean-room and validation sandbox sizing (backend)

| Variable | Default | Meaning |
|---|---|---|
| `LABS_CLEANROOM_MAX_CONCURRENT` | `4` | Clean-room grader sandboxes per backend process (student Checks + build verification). Use `2` on a 4-CPU node. Keep `LAB_VERIFY_PARALLEL_PER_ORG` below it. |
| `LABS_VALIDATION_CPU_REQUEST_PCT` | `25` | Kubernetes only: validation/clean-room Pod CPU request as % of its limit (1 CPU -> 250m). |
| `LABS_VALIDATION_MEMORY_REQUEST_PCT` | `50` | Kubernetes only: same for memory (512Mi -> 256Mi). Below 100 these Pods are Burstable QoS and are evicted first under node memory pressure; session Pods keep requests == limits. |

## LLM Provider

Optional — leave `LLM_PROVIDER=disabled` to skip AI features entirely (course
generation, revision plans, hints). Fatal at startup if
`LLM_PROVIDER != disabled` and `LLM_API_KEY` is empty.

| Variable | Default | Meaning |
|---|---|---|
| `LLM_PROVIDER` | `disabled` | `anthropic`, `gemini` or `disabled` |
| `LLM_API_KEY` | – | Secret. Required unless `disabled` |
| `LLM_MODEL` | provider default: `claude-sonnet-4-6` (anthropic), `gemini-3.8-flash` (gemini) | Model id sent on every call and shown on `/platform/ai-usage`. When it does not belong to the provider (a `claude-*` model with `gemini`) the backend logs an error and uses the provider default, unless `LLM_BASE_URL` points at a gateway |
| `LLM_BASE_URL` | provider's public API | Optional OpenAI-compatible gateway (gemini) |
| `LLM_TIMEOUT` | `30s` | Per-call timeout |

Where the chart is used, `LLM_PROVIDER` and `LLM_API_KEY` usually sit in the Secret while `config.LLM_MODEL` sits in the ConfigMap; the Secret wins for any key in both.

### Embeddings (backend only)

Optional, independent of `LLM_PROVIDER`. Used by the AI connector to detect content the student already
has under different words (`docs/ai-connector.md`, "Duplicate detection"). Unset = trigram matching only.

| Variable | Default | Meaning |
|---|---|---|
| `EMBED_BASE_URL` | unset (disabled) | OpenAI-compatible base URL; the backend calls `POST {EMBED_BASE_URL}/embeddings` with a 3s timeout |
| `EMBED_API_KEY` | unset | Secret. Sent as a Bearer token when set |
| `EMBED_MODEL` | unset | Embedding model id. Fatal at startup if `EMBED_BASE_URL` is set without it. Changing it re-embeds lazily |
| `EMBED_DIMS` | `0` | Requested vector size (`dimensions`); `0` keeps the model's own |
| `EMBED_DUP_THRESHOLD` | `0.88` | Cosine at or above this is a duplicate (`add_path_items` refuses it). Uncalibrated default: tune per model |
| `EMBED_RELATED_THRESHOLD` | `0.78` | Cosine at or above this is reported as related. Must be <= the duplicate threshold |

### Nightly AI Revision Digest cost caps (backend only)

`LLM_COST_INPUT_PER_MTOK`/`LLM_COST_OUTPUT_PER_MTOK` default to Gemini 2.5
Flash list rates. At ~3k input + ~800 output tokens/digest that's
~$0.003/digest, so the `DIGEST_USER_MONTHLY_BUDGET_USD`/
`DIGEST_GLOBAL_MONTHLY_BUDGET_USD` defaults are a runaway guard (~170 digests
of headroom per user), not rationing — raise or lower per deployment via env,
no code change needed.

### AI usage tracking (backend only)

Every LLM call is recorded (org, user, model, feature, tokens, estimated cost, latency, outcome) and shown at
`/platform/ai-usage`. Cost is estimated from `LLM_PRICES`, a JSON object of USD per million tokens keyed by model
name prefix (longest prefix wins, so a dated model id matches its base name), for example
`{"claude-sonnet-4-6": {"input": 3, "output": 15}}`. A model not listed costs `LLM_COST_INPUT_PER_MTOK` /
`LLM_COST_OUTPUT_PER_MTOK`. An invalid value is fatal at startup. Raw per-call rows are purged after
`RETENTION_AI_USAGE_RAW_DAYS` (default 30); the daily rollup after `RETENTION_AI_USAGE_DAILY_DAYS` (default 730).
Per-org monthly budgets are set by the platform owner on the same page, not by env.

## Domain (prod only)

`DOMAIN` is used by Caddy to obtain a TLS certificate via ACME (Let's
Encrypt) — must be a real domain with DNS already pointing at the server
before deploying.

## Observability (prod only)

`GRAFANA_ADMIN_PASSWORD` sets the Grafana admin login (`docker-compose.prod.yml`'s
`grafana` service) — Prometheus itself has no credentials since it's never
port-published (see docs/infrastructure.md's Observability section). Not read
by the Go backend at all, just passed straight to the Grafana container.

## Backups (prod only)

Used by `scripts/backup-prod.sh` / `scripts/restore-prod.sh`.
`BACKUP_ALERT_WEBHOOK` is a Slack/Discord/generic incoming-webhook URL posted
to if a backup or restore run fails.

## Dev tunnel note (`backend/.env` example)

`FRONTEND_URL` doubles as the tunnel URL: a Caddy container (`Caddyfile.dev`)
fronts the frontend, this backend (including `/oauth`, `/.well-known`,
`/mcp`, not just `/api/*`), MinIO, and labproxy behind one origin/port (only
Caddy publishes a host port in `docker-compose.dev.yml`), so the whole app is
reachable from another device through the tunnel. This also changes the
WebAuthn RPID/RPOrigin (derived from `FRONTEND_URL`) and the CORS-allowed
origin — expected, not a bug: any passkey registered under the old
`localhost` RPID stops working until re-registered under the new host.
Disposable/testing-only: rotates every time the tunnel container restarts;
revert both URLs to `localhost` when done.

## Audit-remediation variables (backend)

| Var | Default | Purpose |
|---|---|---|
| `METRICS_TOKEN` | – | Bearer token for `/metrics`; endpoint returns 404 in production when unset. On Kubernetes `scripts/deploy-k8s.sh` generates it and Prometheus reads it from the app Secret |
| `PUBLIC_RATE_LIMIT_MAX` / `_WINDOW` | 120 / 1m | Per-IP budget on public routes |
| `OAUTH_REGISTER_RATE_LIMIT_MAX` / `_WINDOW` | 10 / 1h | Per-IP budget on `/oauth/register` |
| `TURNSTILE_SITE_KEY` | – (required outside `ENV=development`) | Public Cloudflare Turnstile widget key. The frontend reads it at request time from `GET /api/public/captcha`, so no rebuild is needed to change it. Chart: `config.TURNSTILE_SITE_KEY` |
| `TURNSTILE_SECRET_KEY` | – (required outside `ENV=development`) | Secret half of the same widget; gates register/login/forgot-password/access requests (`X-Captcha-Token`). In dev, either key unset turns the CAPTCHA off |
| `CAPTCHA_DISABLED` | `false` | The one switch: `true` hides the widget and stops requiring a token. Refused at startup when `ENV=production` (the backend exits); allowed in `staging`. Restart the backend to apply |
| `CAPTCHA_BYPASS_SECRET` | – | Shared with the frontend server (same var) so demo login and admin password reset can skip the widget; empty = no bypass |
| `USER_RATE_LIMIT_MAX` / `_WINDOW` | 600 / 1m | Per-user budget, authenticated routes |
| `LLM_USER_MAX_PER_HOUR` / `_PER_DAY` | 60 / 300 | Per-user LLM call caps (429 when exceeded) |
| `LLM_GLOBAL_DAILY_BUDGET_USD` | `0` (off) | Estimated AI spend per UTC day across all organisations; at the cap, org-scoped AI calls stop until midnight UTC and platform admins are alerted once |
| `PAYMENT_RECONCILE_STALE_MINUTES` | 30 | Age before a stuck payment is alerted on |
| `MAX_BODY_BYTES` | 8 MiB | Global request body cap |
| `AUTH_MAX_BODY_BYTES` | 16 KiB | Body cap on unauthenticated `/api/auth/*` routes (413 above it) |
| `LABPROXY_ALLOWED_ORIGINS` | – (required) | Origins allowed to open lab terminals |
| `LABS_PIDS_LIMIT`, `LABS_NETWORK_PER_SESSION`, `LABS_NETWORK_INTERNAL`, `LABS_PROXY_CONTAINER` | see docs/labs.md | Lab isolation |
| `OPS_QUEUE_STALE_MINUTES` | `15` | ops.health alerts when a queued job has waited longer than this |
| `OPS_BACKUP_STALE_HOURS` | `0` (off; `.env.prod.example` sets `26`) | ops.health alerts when no successful backup is recorded within this many hours, or the latest restore drill failed (docs/backup-dr.md) |
| `OPS_EMAIL_DEAD_RATE_PERCENT` | `50` | ops.health alerts when this % of email.send jobs finished dead in the last 15 min |
| `OPS_EMAIL_DEAD_MIN_SAMPLE` | `5` | Minimum finished email.send jobs in that window before the rate is evaluated |
| `RETENTION_*_DAYS` | see `.env.example` | Retention windows (0 disables); includes `RETENTION_MCP_CONNECTION_DAYS` (default 90, revoked/expired MCP connections) |

Frontend: `GRIEVANCE_OFFICER_NAME/EMAIL`, `SECURITY_CONTACT_EMAIL`, `DPA_CONTACT_EMAIL` (legal pages).
