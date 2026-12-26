# backend/internal/config

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## captcha.go

### `func resolveCaptcha`

resolveCaptcha returns the Turnstile key pair in force. Both keys come back
set (CAPTCHA on: the frontend renders the widget and the API demands a token)
or both empty (off: neither does), so the two can never disagree. Outside
development a missing key is a startup error unless CAPTCHA_DISABLED=true.
CAPTCHA_DISABLED=true is itself a startup error when ENV is exactly
"production" (not IsProd, which also covers staging), so production cannot
run without the CAPTCHA.

## llm.go

### `func resolveLLMModel`

resolveLLMModel picks the model sent to the AI provider. Empty LLM_MODEL means
the provider's own current default (anthropic: claude-sonnet-4-6, gemini:
gemini-3.8-flash), so switching LLM_PROVIDER never sends one vendor's model
name to the other. The chart's ConfigMap carries LLM_MODEL while the provider
usually comes from the Secret, so a mismatch (a claude-* model with
LLM_PROVIDER=gemini) is logged and replaced with the provider default instead
of every AI call failing at runtime. With LLM_BASE_URL set (a gateway that renames models) the name is
not checked.

## config.go

### `type Config`

Config holds all validated runtime configuration for the server.
Fatal exit on startup if any required field is missing or insecure.

Server

AppVersion is the release (or commit) the running image was built from; the chart sets it from image.tag.

AppCommit and AppBuild identify the CI build (short sha, build number); empty when the deploy sets neither.

AppBuiltAt is the UTC time of the deploy that built this release (RFC 3339).

TrustedProxyCIDRs lists the networks whose X-Forwarded-For / X-Real-IP
headers may be believed. Any other peer's forwarding headers are ignored
and RemoteAddr is used instead — otherwise a client could mint an
unlimited number of rate-limit buckets just by varying the header.

TrustedClientIPHeader (TRUSTED_CLIENT_IP_HEADER) names the header the edge
writes with the browser's IP (CF-Connecting-IP behind Cloudflare). Behind the
tunnel, Traefik rewrites X-Forwarded-For to the cloudflared pod's address, so
without it every direct /api request looks like it came from 10.42.x. Only
believed from a TrustedProxyCIDRs peer (middleware/trustedip.go).

Database / Redis

Secrets — enforced: non-empty, no "change_me" prefix, >= 32 bytes

LabTokenSecret signs lab ws-tokens and derives per-session container
credentials. Distinct from JWTSecret so labproxy (which holds it) can
never forge login tokens.

JWTSecretPrevious and EncryptionKeyPrevious are the keys being rotated out:
still accepted for verification/decryption, never used to sign or encrypt.
Set them for one access-token / re-encryption window, then unset.

PresenceIDSecret signs the anonymous ids handed to guests of public pages (internal/presence). No default:
a guessable key would let anyone mint ids and inflate community stats.

DigestUnsubscribeSecret signs the one-click unsubscribe links in digest
emails (internal/digest). Must stay stable: rotating it kills every link
already sent.

Password policy. The breach check is a k-anonymity lookup against the
Pwned Passwords range API (see auth.checkBreachCorpus) — the password
never leaves the process. It fails open, so disabling it only removes a
strengthening layer; it is not load-bearing.

Token TTLs

RefreshReuseGrace: a refresh token rotated less than this long ago is a
benign multi-tab race (access token reissued), not theft (family revoked).

Tenancy

Frontend / self URL

CORSExtraOrigins lets additional origins through corsMiddleware besides
FrontendURL — e.g. hitting the app via both a Caddy dev proxy
(http://localhost) and the frontend dev server directly
(http://localhost:3000) in the same session. FrontendURL alone still
drives WebAuthn RPID/RPOrigin and OAuth redirects.

MCPPublicURL is the address external MCP clients (Claude, ChatGPT) use to
reach this server's OAuth/MCP endpoints — defaults to BackendURL, but can
be overridden independently (e.g. a tunnel URL while developing locally)
without disturbing BackendURL, which also builds the Google/GitHub OAuth
callback URLs already registered exactly with those providers.

WebAuthn (passkey login) relying-party config — RPID/RPOrigin derive
from FrontendURL; only the display name is a real env var.

Social OAuth

SMTP

BrevoAPIKey switches email delivery from SMTP to Brevo's HTTPS
transactional email API (see mailer.BrevoAPISender) — needed on hosts
that block outbound SMTP ports (e.g. Render's free tier). Empty means
deliver over SMTP as before, unchanged from every deploy that isn't on
such a host.

BrevoWebhookSecret authenticates Brevo's delivery webhooks
(POST /api/webhooks/email/brevo): Brevo is configured to send it as
"Authorization: Bearer <secret>". Empty disables the endpoint (503),
never leaves it open.

DevEmailAllowlist: recipients that receive real email even in local
dev (see ShouldSendRealEmail) — comma-separated via
DEV_EMAIL_ALLOWLIST. Empty means local dev never sends real mail,
the original all-or-nothing behavior.

SignupMode (SIGNUP_MODE): "open" lets anyone create an account; "closed"
only lets in SignupAllowedEmails (SIGNUP_ALLOWED_EMAILS, comma-separated)
and people holding a pending invite — everyone else can request access.
Existing accounts sign in either way. This is only the initial value: once
a super_admin saves one in the UI, platformsettings.SignupMode wins.

SeedRemoteDevDB: explicit opt-in (DEV_SEED_REMOTE_DB) to load dev fixtures
into a non-local database such as a dedicated Neon dev branch. Never
takes effect outside ENV=development (see ShouldSeedDev).

Outbound email resilience (see docs/email-job-resilience-checklist.md).
Breaker: pause all sends for EmailBreakerCooldown after
EmailBreakerThreshold consecutive transient/throttle failures.
EmailThrottleBackoff is the minimum re-queue delay after a provider 4xx.
EmailOrgMaxPerMinute/Day cap sends per org (org_settings.jobs
email_max_per_minute/email_max_per_day override). InviteSendDelay paces
sends inside an invite.bulk chunk.

Rate limiting
Workspace holds the Project Workspace rate limits
(docs/project-workspace-plan/02-auth-security.md §4.3); each field's
window is in its name.

MFAFailMax is the wrong second-factor codes an account may accumulate in
24h before MFA verification is refused and its challenges are dead.

Public (unauthenticated) per-IP budgets, authenticated per-user budget
and per-user LLM call caps. See api.NewRouter and ai.QuotaProvider.

PublicMCPRateLimitMax is the per-IP budget of the no-sign-in MCP endpoint (/mcp/public). Higher than
PublicRateLimitMax because AI vendors send many users' requests from shared addresses.

MetricsToken is the bearer token Prometheus presents to /metrics. When
empty, /metrics is closed in production (it is reachable from the public
internet on hosts that expose the container directly, e.g. Render).

PaymentReconcileStaleMinutes is how long a purchase/payment event may stay
unresolved before the reconcile job alerts on it.

Coupon-code attempts per user per window. A coupon code is a
guessable secret worth money ("LAUNCH25"), and both the preview and
checkout endpoints tell the caller whether one exists, so an
authenticated student can otherwise brute-force the org's discounts at
request speed.

Analytics reads per user per window. The queries aggregate over a
course's whole enrollment, so they are budgeted per user.

Lab-authoring AI ticket drafts per user per window. Only cache misses
(real LLM calls) count; a repeated (recipe, persona) draft is free.

Lab-authoring builds: instructor builds per rolling day, and how many
verification sandboxes one org may run at once across ALL workers (Redis semaphore).

LabBuildValidatePodsMax caps validation sandboxes (render, verify runs
and runtime probes together) across ALL workers and orgs (Redis
semaphore). Size it to the lab node pool's spare CPU / 1 CPU per pod.

LabBuildDeadline: a build still waiting for validation capacity this
long after it was queued fails as an infrastructure failure.

LabsPodUnschedulableGrace: how long a validation Pod may stay
Unschedulable before the Kubernetes runtime gives up on it.

LabsSessionUnschedulableGrace: how long a STUDENT session pod may stay Unschedulable before the
session fails with "no capacity" (LABS_SESSION_UNSCHEDULABLE_GRACE). 0 (default) waits for the whole
provisioning deadline, which suits a cluster whose autoscaler adds nodes; a fixed-size node should set a few seconds.

Code execution (coding-question auto-grading).
Piston takes priority when both are set; Judge0 is the fallback.
When neither URL is set the executor is unconfigured and coding answers stay
pending until an instructor grades them manually — MCQ grading is unaffected.

LabSnippetDailyLimit caps POST /api/labs/run executions per user per 24h.

LabsFreePoolMaxConcurrent caps concurrent hosted lab sessions started by
free-tier individuals (LABS_FREE_POOL_MAX_CONCURRENT); 0 disables the cap.

LabsHostMonthlyCostPaise is the fixed monthly cost of the lab host in
paise (LABS_HOST_MONTHLY_COST_PAISE); the lab-economics page divides it
by usage to get cost per lab-hour and per learner. 0 = not declared.

Lab sandbox runtime: "docker" (shells out to the Docker CLI against a
mounted host socket — VPS/Compose deploys) or "kubernetes" (creates one
Pod per lab session via the in-cluster API — K8s deploys). Any other
value falls back to "docker".

Total warm lab containers allowed across all labs (0 disables warming).
Per-lab targets come from the metrics-driven planner, capped by this.

LabsWarmPoolOverrides is the raw LABS_WARM_POOL_OVERRIDES value: a
comma-separated "image=mode[:size]" list overriding the warm-pool
planner's automatic sizing for specific images (e.g.
"mindforge/lab-k8s:1.31=fixed:2,mindforge/lab-docker:27=off"). Parsed by
labs.ParseWarmPoolOverrides, which owns the semantics; config only
carries the string so the parsing rules live next to the type that
defines them.

Unset means every image is sized automatically, which is the intended
steady state — the planner sizes from measured demand and measured
warm-start latency, so these overrides are for incidents ("stop warming
this image") and load tests, not routine tuning. Deliberately operator
config rather than a per-org admin setting: the pool is one shared
resource across every tenant, so an org-level write would let one
customer's admin resize infrastructure the rest depend on.

LabsImageProfiles maps a lab environment image to the name of the
ImageProfile (labs.ImageProfile) it should be classified as — parsed
from LABS_IMAGE_PROFILES, a comma-separated "image:profileName" list
(e.g. "mindforge/lab-docker:27:nested-docker,mindforge/lab-k8s:1.31:
nested-docker" — the image itself may contain its own ":" tag; only
the LAST colon in each entry separates the profile name). Unset/empty
means no image is classified: every lab runs with the platform's
normal --cap-drop ALL, no-new-privileges, no-added-capabilities
container; nothing about existing labs changes. Profile names are
resolved against a small in-code catalog (main.go) when the runtimes
are constructed — an unknown name is a fatal startup error there. Even
for a classified image, an elevated profile (e.g. "nested-docker")
only takes effect for an org whose lab_org_config.allowed_images
explicitly includes that image (see labs.Service.StartSession) —
operator config and org-plan gating both have to agree. See
docs/labs.md "Nested Docker labs" before mapping any image to the
"nested-docker" profile on a host that also runs Postgres/Redis/MinIO/
the backend (which already holds docker.sock) — a nested-Docker
container must be treated as potentially host-root and belongs on an
isolated lab host/node pool.

LabsNestedDockerRuntime, when set to "sysbox-runc", switches the Docker
runtime's nested-image containers to `--runtime sysbox-runc` (no added
capabilities at all) instead of the rootless-dind capability set. Only
takes effect if the host actually has sysbox-runc installed. Empty =
rootless-dind flags (the default, host-independent option).

LabsNestedDockerRuntimeClass sets the Kubernetes RuntimeClassName
(e.g. "sysbox-runc" or "kata-containers") for nested-image Pods. The
Kubernetes runtime has no equivalent of Docker's --cap-add flags, so a
nested-image lab on the kubernetes runtime REQUIRES this to be set —
KubernetesContainerService.startPod fails the session loudly rather
than approximate elevated capabilities on a shared node pool with no
RuntimeClass isolation.

LabsImageRegistry, when set, is prepended ("<registry>/<image>") to a
lab environment image before the Kubernetes runtime pulls it — e.g.
"localhost:5000" (a local dev registry) or "ghcr.io/youruser". Content
frontmatter and LABS_IMAGE_PROFILES keep bare image names
(e.g. "mindforge/lab-k8s:1.31") so they stay identical across every
environment; only this value differs per deploy. Classification
against LabsImageProfiles happens on the bare name BEFORE this prefix
is applied, so profile mappings never need the registry either. Empty
(the default) leaves images bare, requiring them to already be present
wherever the runtime pulls from (e.g. imported into k3s's containerd
directly) — unchanged from before this setting existed. The Docker
runtime never uses this: it shares the same image store `docker build`
writes to, so a registry is never needed there.

LabsPidsLimit caps processes per lab container (LABS_PIDS_LIMIT).

LabsCleanRoomMaxConcurrent caps simultaneous clean-room grader sandboxes
per backend process (LABS_CLEANROOM_MAX_CONCURRENT, default 4; 2 on a
4-CPU node). LAB_VERIFY_PARALLEL_PER_ORG must stay below it.

LabsValidationCPURequestPct / LabsValidationMemoryRequestPct set a
Kubernetes validation/clean-room pod's resource REQUESTS as a percentage
of its limits (LABS_VALIDATION_CPU_REQUEST_PCT, default 25;
LABS_VALIDATION_MEMORY_REQUEST_PCT, default 50). Below 100 the pod is
Burstable instead of Guaranteed: it schedules on a small node but is
among the first evicted under node memory pressure. Student session pods
keep requests == limits.

LabsSessionCPURequestPct sets a student session / warm pod's CPU REQUEST as a
percentage of its CPU limit (LABS_SESSION_CPU_REQUEST_PCT, default 100). CPU is
compressible, so a lower value only lets more labs schedule on a small node (a
2-CPU nested-docker lab beside other labs on 4 cores); memory stays fully reserved.

LabsGradeTimeout bounds one whole clean-room Check (sandbox start, seed,
every grade.sh mode) (LABS_GRADE_TIMEOUT). Must cover the slowest real
grader run on a loaded host, not the typical one.

HTTPReadHeaderTimeout bounds reading request headers (HTTP_READ_HEADER_TIMEOUT).
Not a whole-request ReadTimeout: that one also cancels r.Context() mid-handler.

MaxBodyBytes caps non-multipart request bodies (MAX_BODY_BYTES).

AuthMaxBodyBytes caps bodies on the unauthenticated /api/auth routes
(AUTH_MAX_BODY_BYTES). Far below MaxBodyBytes: credentials are tiny, and
a caller that has not signed in yet gets no room to push megabytes.

LabsNetworkPerSession gives each lab container its own Docker network
(LABS_NETWORK_PER_SESSION); LabsNetworkInternal makes those networks
egress-less (LABS_NETWORK_INTERNAL); LabsProxyContainer is the labproxy
container joined to each (LABS_PROXY_CONTAINER).

CaptureStorageQuotaBytes caps the stored capture uploads (images, PDFs)
per user (CAPTURE_STORAGE_QUOTA_BYTES); dismissing a capture frees its share.

LabsStorageQuotaEnabled adds --storage-opt size to direct-Docker lab
containers (LABS_STORAGE_QUOTA_ENABLED); needs overlay2 on XFS pquota.
On by default so a host is never left without a disk cap by accident; local dev on Docker Desktop turns it off.
Off by default here (local dev); the lab agent defaults it on.

LabsAgentURL, when set, routes the Docker runtime through the lab agent
on the separate lab host (LABS_AGENT_URL) over mTLS: LabsAgentCAFile
verifies the agent's server cert, LabsAgentCertFile/KeyFile are this
backend's client identity.

Object storage (MinIO / S3-compatible).
When MinioAccessKey is empty, avatar upload returns 503; other features unaffected.

MinioPublicEndpoint/MinioPublicUseSSL build the URLs handed back to the
browser. They default to the internal values but must be overridden
whenever MinioEndpoint is a Docker-network-only hostname (e.g. "minio:9000")
that isn't resolvable outside the compose network.

MinioPrivateBucket holds objects that must NEVER be reachable by a
public-read bucket policy or a presigned URL (docs/debug-labs.md §B5's
storage note): lab-kind grader bundles, which contain hidden tests and
reference fixes, and workspace bundles, which the student's own
container reads via server-side stream-in, never a browser fetch. See
storage.PrivateStore / storage.NewPrivateMinioClient — a distinct
bucket from MinioBucket (whose EnsureBucket deliberately grants
anonymous s3:GetObject for browser-served assets like avatars).

LLM provider (AI course generation and interview prep).
LLMProvider: "anthropic" | "gemini" | "disabled"
Fatal on startup if LLMProvider != "disabled" and LLMAPIKey is empty.

Embeddings (semantic duplicate detection in the AI connector, mcpconnect/related.go): an
OpenAI-compatible POST {EmbedBaseURL}/embeddings. Disabled unless EMBED_BASE_URL is set, which then
requires EMBED_MODEL. EmbedDims 0 keeps the model's own vector size.

Cosine thresholds: at or above EmbedDupThreshold an existing item is a duplicate (add_path_items
refuses it); at or above EmbedRelThreshold it is reported as related.

Nightly AI revision digest (internal/digest) cost control. Per-token
rates default to Gemini 2.5 Flash list pricing; at ~3k input + ~800
output tokens/digest that's ~$0.003/digest, so the budget defaults
below are a runaway guard (~170 digests of headroom per user), not
rationing — raise or lower per-deployment via env, no code change.

LLMPrices is a JSON object of per-model list prices in USD per million
tokens, {"<model prefix>": {"input": 3, "output": 15}}; a model not listed
is priced at LLMCostInputPerMTok / LLMCostOutputPerMTok. See aiusage.ParsePrices.

AI evaluation worker pool (subjective question grading).

Job management system (worker pool, orphan reaper, distributed leader).

Ops health checks (jobs/handlers/ops_health.go).

0 disables the stale-backup alert

Calendar reminder job — how far ahead of an event's starts_at the
reminder email fires. No per-event/per-user override yet.

Retention windows in days for the retention.purge job (DPDP s.8(7)).
0 disables purging that class. Sensitive classes default short; audit
trails default to at least the 180-day CERT-In log minimum.

Raw per-call AI usage rows are purged after RetentionAIUsageRawDays; the
daily rollup after RetentionAIUsageDailyDays.

Payments (course purchases). Each gateway is independently optional —
payments.Registry.FromConfig registers only the ones with a secret
key set, falling back to payments.StubProvider in non-production when
neither is configured. A gateway's webhook secret is required the
moment its secret key is set (enforced below) since a checkout that
can charge but never confirm is worse than one that's simply absent.
TurnstileSiteKey and TurnstileSecretKey enable the Cloudflare Turnstile CAPTCHA on
signup, login, forgot-password and access requests; both set or both empty (resolveCaptcha).
CaptchaBypassSecret is the optional shared secret the Next.js server sends
for its own server-to-server calls (demo login, admin password reset).

PaymentsDefaultProvider selects which registered provider StartCheckout
uses when a request doesn't name one explicitly. Empty = whichever
provider happens to be registered first (fine when only one is
configured; set explicitly once both are).

PaymentsCurrency is the single platform currency course prices are
charged in — course_purchases carries a currency column per row, but
nothing today lets a course price a currency other than this. Defaults
to INR. Every *_cents amount in the API is this currency's smallest
unit (paise for INR), which is also what both Stripe and Razorpay
expect on the wire, so amounts pass through to either gateway unscaled.

### `func Load`

Load reads all env vars, validates required/secure fields, and returns Config.
Calls log.Fatal (via slog + os.Exit(1)) if any required constraint is violated.

ENV is whitelisted rather than free-form. Every production safeguard —
the Secure cookie flag, sending real email instead of logging tokens,
suppressing account-enumeration detail — keys off IsProd(), so a typo
("prod", "Production") silently ran the server in development mode with
verification and reset tokens exposed. Fail at startup instead.

Required non-empty string fields

Required secret fields: non-empty, not a change_me placeholder, >= 32 bytes

WebAuthn RP identity derives from FrontendURL: RPID is the bare hostname
(no scheme/port — the spec calls this the "effective domain"), RPOrigin
is the full origin the browser's navigator.credentials call must match.

Parse token TTLs

Parse rate limit config

must stay below LABS_CLEANROOM_MAX_CONCURRENT or builds starve student Checks

Defaults to the RFC 1918 / loopback ranges, which covers the normal
deployment where the Next.js server and an ingress proxy share a private
network with this service. Set explicitly when the proxy is elsewhere.

Code execution (optional — coding grading degrades gracefully when unset)

ponytail: 0.88 / 0.78 are uncalibrated starting points; tune per embedding model from real hits.

A gateway that can take money but never confirm it is worse than one
that's simply not configured — fail startup rather than let that ship.

SMTP_HOST defaults to the local dev relay (Mailpit) when unset. That's
convenient locally but dangerous in prod: a missing env var doesn't fail
startup, it silently points every send at a relay that doesn't exist —
the failure only surfaces later, per-job, after retries are exhausted.

### `func (Config) PasswordPolicy`

IsProd returns true for every deployed environment — that is, anything other
than a developer's local stack. It is deliberately written as "not
development" rather than "== production" so that an environment name this
build does not recognise fails *closed* (secure cookies on, real email, no
token echoing). Load() already whitelists ENV, so the only way to reach here
with an unexpected value is a new environment name added without updating
requireEnum — and that must not silently disable the production safeguards.

### `func (Config) IsLocalDev`

IsLocalDev reports whether this is a local developer stack, where auth tokens
may be logged to stdout in place of sending mail. Distinct from !IsProd() so
the two concerns cannot drift apart again.

### `var localDBHosts`

localDBHosts are the only DATABASE_URL hosts dev fixtures may be seeded into:
loopback, or the compose Postgres service. Local dev can point at the shared
Neon database, and ENV=development alone must not seed fixtures into it.

### `func (Config) SignupAllowlisted`

SignupAllowlisted reports whether email is in SIGNUP_ALLOWED_EMAILS, which
may create an account even while sign-ups are closed. A pending invite also
admits an email; that needs the database, see auth.CanCreateAccount.

### `func (Config) ShouldSeedDev`

ShouldSeedDev reports whether dev fixtures load at startup: development only,
into a local database, or into a remote one only when DEV_SEED_REMOTE_DB is
set. The fixtures create accounts with a published password, so a deployed
environment must never match.

### `func (Config) IsLocalDB`

IsLocalDB reports whether DATABASE_URL points at a local Postgres. Fails
closed: an unparseable URL counts as remote.

### `func (Config) ShouldSendRealEmail`

ShouldSendRealEmail reports whether an email to `to` should actually be
delivered rather than logged to stdout ("DEV EMAIL: ..."). Always true
outside local dev. Inside local dev, true only when `to` is in
DevEmailAllowlist — so a developer can verify real delivery against their
own inbox (e.g. testing SMTP config) without every seed/fake account's
auth email silently attempting delivery to an address nobody reads.

### `func (Config) EmailFromHeader`

EmailFromHeader renders the RFC 5322 "From:" header value — display name
plus address, properly quoted/escaped. The bare EmailFrom address is used
separately as the SMTP envelope sender (MAIL FROM), which does not accept
the "Name <addr>" form.

### `func applyMinioEnv`

─── helpers ──────────────────────────────────────────────────────────────────

applyMinioEnv fills the object-store fields from the MINIO_* environment.

### `func LoadMinioOnly`

LoadMinioOnly returns a Config with only the object-store fields populated,
for CLI tools (coursegen blocks sync) that need the private bundle store but
none of the server's other required configuration (Load exits the process
when a server-only variable is missing).

### `func getEnvCIDRs`

getEnvCIDRs parses a comma-separated CIDR list, falling back to defaults when
unset. Fatal on a malformed entry so a typo cannot silently shrink the set of
proxies whose forwarding headers are trusted.

### `func validateProduction`

validateProduction rejects the development defaults and shared secrets that
must never reach a production deployment. Called after the per-secret checks.

### `func getEnvList`

getEnvList parses a comma-separated env var into a trimmed, non-empty-entry
slice. No entry-shape validation (unlike getEnvCIDRs) — callers like
DevEmailAllowlist just need plain strings compared case-insensitively.

### `func getEnvImageProfiles`

getEnvImageProfiles parses a comma-separated "image:profileName" list
(LABS_IMAGE_PROFILES) into image -> profile name. Each entry is split on
its LAST colon, not the first, since the image itself commonly contains
its own ":" tag (e.g. "mindforge/lab-docker:27:nested-docker" splits into
image "mindforge/lab-docker:27" and profile name "nested-docker"). Unset
or empty returns nil — callers that check len(...) > 0 to gate a feature
behave identically either way, but nil more honestly represents "not
configured". Fatal on a malformed entry (no colon, or a colon at either
edge) so a typo'd env var fails loudly at startup instead of silently
leaving an image unclassified.

### `func ParseImageProfiles`

ParseImageProfiles parses the LABS_IMAGE_PROFILES format; also used by the
lab agent, which has no full Config.

### `type WorkspaceLimits`

WorkspaceLimits are the Project Workspace rate limits, all overridable via
WORKSPACE_* env vars.
