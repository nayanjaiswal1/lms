package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/captcha"

	"github.com/nayanjaiswal1/kit/pwpolicy"
)

// Config holds all validated runtime configuration for the server.
// Fatal exit on startup if any required field is missing or insecure.
type Config struct {
	// Server
	Port string
	Env  string
	// AppVersion is the release (or commit) the running image was built from; the chart sets it from image.tag.
	AppVersion string
	// AppCommit and AppBuild identify the CI build (short sha, Jenkins build number); empty outside CI.
	AppCommit string
	AppBuild  string
	// AppBuiltAt is the UTC time of the deploy that built this release (RFC 3339).
	AppBuiltAt string

	// TrustedProxyCIDRs lists the networks whose X-Forwarded-For / X-Real-IP
	// headers may be believed. Any other peer's forwarding headers are ignored
	// and RemoteAddr is used instead — otherwise a client could mint an
	// unlimited number of rate-limit buckets just by varying the header.
	TrustedProxyCIDRs []string

	// Database / Redis
	DatabaseURL string
	RedisURL    string

	// Secrets — enforced: non-empty, no "change_me" prefix, >= 32 bytes
	JWTSecret string
	// LabTokenSecret signs lab ws-tokens and derives per-session container
	// credentials. Distinct from JWTSecret so labproxy (which holds it) can
	// never forge login tokens.
	LabTokenSecret string
	CookieSecret   string
	EncryptionKey  string
	// JWTSecretPrevious and EncryptionKeyPrevious are the keys being rotated out:
	// still accepted for verification/decryption, never used to sign or encrypt.
	// Set them for one access-token / re-encryption window, then unset.
	JWTSecretPrevious     string
	EncryptionKeyPrevious string
	// PresenceIDSecret signs the anonymous ids handed to guests of public pages (internal/presence). No default:
	// a guessable key would let anyone mint ids and inflate community stats.
	PresenceIDSecret string

	// DigestUnsubscribeSecret signs the one-click unsubscribe links in digest
	// emails (internal/digest). Must stay stable: rotating it kills every link
	// already sent.
	DigestUnsubscribeSecret string

	// Password policy. The breach check is a k-anonymity lookup against the
	// Pwned Passwords range API (see auth.checkBreachCorpus) — the password
	// never leaves the process. It fails open, so disabling it only removes a
	// strengthening layer; it is not load-bearing.
	PasswordBreachCheckEnabled bool
	PasswordBreachAPIURL       string
	PasswordBreachTimeout      time.Duration

	// Token TTLs
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	// RefreshReuseGrace: a refresh token rotated less than this long ago is a
	// benign multi-tab race (access token reissued), not theft (family revoked).
	RefreshReuseGrace    time.Duration
	EmailVerificationTTL time.Duration
	PasswordResetTTL     time.Duration

	// Tenancy
	DefaultOrgID string

	// Frontend / self URL
	FrontendURL string
	BackendURL  string

	// CORSExtraOrigins lets additional origins through corsMiddleware besides
	// FrontendURL — e.g. hitting the app via both a Caddy dev proxy
	// (http://localhost) and the frontend dev server directly
	// (http://localhost:3000) in the same session. FrontendURL alone still
	// drives WebAuthn RPID/RPOrigin and OAuth redirects.
	CORSExtraOrigins []string

	// MCPPublicURL is the address external MCP clients (Claude, ChatGPT) use to
	// reach this server's OAuth/MCP endpoints — defaults to BackendURL, but can
	// be overridden independently (e.g. a tunnel URL while developing locally)
	// without disturbing BackendURL, which also builds the Google/GitHub OAuth
	// callback URLs already registered exactly with those providers.
	MCPPublicURL string

	// WebAuthn (passkey login) relying-party config — RPID/RPOrigin derive
	// from FrontendURL; only the display name is a real env var.
	WebAuthnRPID          string
	WebAuthnRPOrigin      string
	WebAuthnRPDisplayName string

	// Social OAuth
	GoogleClientID     string
	GoogleClientSecret string
	GitHubClientID     string
	GitHubClientSecret string

	// SMTP
	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPPass      string
	EmailFrom     string
	EmailFromName string

	// BrevoAPIKey switches email delivery from SMTP to Brevo's HTTPS
	// transactional email API (see mailer.BrevoAPISender) — needed on hosts
	// that block outbound SMTP ports (e.g. Render's free tier). Empty means
	// deliver over SMTP as before, unchanged from every deploy that isn't on
	// such a host.
	BrevoAPIKey string

	// BrevoWebhookSecret authenticates Brevo's delivery webhooks
	// (POST /api/webhooks/email/brevo): Brevo is configured to send it as
	// "Authorization: Bearer <secret>". Empty disables the endpoint (503),
	// never leaves it open.
	BrevoWebhookSecret string

	// DevEmailAllowlist: recipients that receive real email even in local
	// dev (see ShouldSendRealEmail) — comma-separated via
	// DEV_EMAIL_ALLOWLIST. Empty means local dev never sends real mail,
	// the original all-or-nothing behavior.
	DevEmailAllowlist []string

	// SignupMode (SIGNUP_MODE): "open" lets anyone create an account; "closed"
	// only lets in SignupAllowedEmails (SIGNUP_ALLOWED_EMAILS, comma-separated)
	// and people holding a pending invite — everyone else can request access.
	// Existing accounts sign in either way. This is only the initial value: once
	// a super_admin saves one in the UI, platformsettings.SignupMode wins.
	SignupMode          string
	SignupAllowedEmails []string

	// SeedRemoteDevDB: explicit opt-in (DEV_SEED_REMOTE_DB) to load dev fixtures
	// into a non-local database such as a dedicated Neon dev branch. Never
	// takes effect outside ENV=development (see ShouldSeedDev).
	SeedRemoteDevDB bool

	// Outbound email resilience (see docs/email-job-resilience-checklist.md).
	// Breaker: pause all sends for EmailBreakerCooldown after
	// EmailBreakerThreshold consecutive transient/throttle failures.
	// EmailThrottleBackoff is the minimum re-queue delay after a provider 4xx.
	// EmailOrgMaxPerMinute/Day cap sends per org (org_settings.jobs
	// email_max_per_minute/email_max_per_day override). InviteSendDelay paces
	// sends inside an invite.bulk chunk.
	EmailBreakerThreshold int
	EmailBreakerCooldown  time.Duration
	EmailThrottleBackoff  time.Duration
	EmailOrgMaxPerMinute  int
	EmailOrgMaxPerDay     int
	InviteSendDelay       time.Duration

	// Rate limiting
	// Workspace holds the Project Workspace rate limits
	// (docs/project-workspace-plan/02-auth-security.md §4.3); each field's
	// window is in its name.
	Workspace           WorkspaceLimits
	AuthRateLimitMax    int
	AuthRateLimitWindow time.Duration
	// MFAFailMax is the wrong second-factor codes an account may accumulate in
	// 24h before MFA verification is refused and its challenges are dead.
	MFAFailMax int

	// Public (unauthenticated) per-IP budgets, authenticated per-user budget
	// and per-user LLM call caps. See api.NewRouter and ai.QuotaProvider.
	PublicRateLimitMax    int
	PublicRateLimitWindow time.Duration
	// PublicMCPRateLimitMax is the per-IP budget of the no-sign-in MCP endpoint (/mcp/public). Higher than
	// PublicRateLimitMax because AI vendors send many users' requests from shared addresses.
	PublicMCPRateLimitMax        int
	OAuthRegisterRateLimitMax    int
	OAuthRegisterRateLimitWindow time.Duration
	UserRateLimitMax             int
	UserRateLimitWindow          time.Duration
	LLMUserMaxPerHour            int
	LLMUserMaxPerDay             int

	// MetricsToken is the bearer token Prometheus presents to /metrics. When
	// empty, /metrics is closed in production (it is reachable from the public
	// internet on hosts that expose the container directly, e.g. Render).
	MetricsToken string

	// PaymentReconcileStaleMinutes is how long a purchase/payment event may stay
	// unresolved before the reconcile job alerts on it.
	PaymentReconcileStaleMinutes int
	// Coupon-code attempts per user per window. A coupon code is a
	// guessable secret worth money ("LAUNCH25"), and both the preview and
	// checkout endpoints tell the caller whether one exists, so an
	// authenticated student can otherwise brute-force the org's discounts at
	// request speed.
	CouponRateLimitMax    int
	CouponRateLimitWindow time.Duration
	// Analytics reads per user per window. The queries aggregate over a
	// course's whole enrollment, so they are budgeted per user.
	AnalyticsRateLimitMax    int
	AnalyticsRateLimitWindow time.Duration
	// Lab-authoring AI ticket drafts per user per window. Only cache misses
	// (real LLM calls) count; a repeated (recipe, persona) draft is free.
	LabAuthorDraftRateMax    int
	LabAuthorDraftRateWindow time.Duration
	// Lab-authoring builds: instructor builds per rolling day, and how many
	// verification sandboxes one org may run at once across ALL workers (Redis semaphore).
	LabBuildsPerUserDay     int
	LabVerifyParallelPerOrg int
	// LabBuildValidatePodsMax caps validation sandboxes (render, verify runs
	// and runtime probes together) across ALL workers and orgs (Redis
	// semaphore). Size it to the lab node pool's spare CPU / 1 CPU per pod.
	LabBuildValidatePodsMax int
	// LabBuildDeadline: a build still waiting for validation capacity this
	// long after it was queued fails as an infrastructure failure.
	LabBuildDeadline time.Duration
	// LabsPodUnschedulableGrace: how long a validation Pod may stay
	// Unschedulable before the Kubernetes runtime gives up on it.
	LabsPodUnschedulableGrace time.Duration
	// LabsSessionUnschedulableGrace: how long a STUDENT session pod may stay Unschedulable before the
	// session fails with "no capacity" (LABS_SESSION_UNSCHEDULABLE_GRACE). 0 (default) waits for the whole
	// provisioning deadline, which suits a cluster whose autoscaler adds nodes; a fixed-size node should set a few seconds.
	LabsSessionUnschedulableGrace time.Duration

	// Code execution (coding-question auto-grading).
	// Piston takes priority when both are set; Judge0 is the fallback.
	// When neither URL is set the executor is unconfigured and coding answers stay
	// pending until an instructor grades them manually — MCQ grading is unaffected.
	PistonURL     string
	PistonTimeout time.Duration
	// LabSnippetDailyLimit caps POST /api/labs/run executions per user per 24h.
	LabSnippetDailyLimit int
	// LabsFreePoolMaxConcurrent caps concurrent hosted lab sessions started by
	// free-tier individuals (LABS_FREE_POOL_MAX_CONCURRENT); 0 disables the cap.
	LabsFreePoolMaxConcurrent int
	// LabsHostMonthlyCostPaise is the fixed monthly cost of the lab host in
	// paise (LABS_HOST_MONTHLY_COST_PAISE); the lab-economics page divides it
	// by usage to get cost per lab-hour and per learner. 0 = not declared.
	LabsHostMonthlyCostPaise int64
	Judge0URL                string
	Judge0Token              string
	Judge0Timeout            time.Duration

	// Lab sandbox runtime: "docker" (shells out to the Docker CLI against a
	// mounted host socket — VPS/Compose deploys) or "kubernetes" (creates one
	// Pod per lab session via the in-cluster API — K8s deploys). Any other
	// value falls back to "docker".
	LabsRuntime      string
	LabsK8sNamespace string

	// Total warm lab containers allowed across all labs (0 disables warming).
	// Per-lab targets come from the metrics-driven planner, capped by this.
	LabsWarmPoolGlobalMax int

	// LabsWarmPoolOverrides is the raw LABS_WARM_POOL_OVERRIDES value: a
	// comma-separated "image=mode[:size]" list overriding the warm-pool
	// planner's automatic sizing for specific images (e.g.
	// "mindforge/lab-k8s:1.31=fixed:2,mindforge/lab-docker:27=off"). Parsed by
	// labs.ParseWarmPoolOverrides, which owns the semantics; config only
	// carries the string so the parsing rules live next to the type that
	// defines them.
	//
	// Unset means every image is sized automatically, which is the intended
	// steady state — the planner sizes from measured demand and measured
	// warm-start latency, so these overrides are for incidents ("stop warming
	// this image") and load tests, not routine tuning. Deliberately operator
	// config rather than a per-org admin setting: the pool is one shared
	// resource across every tenant, so an org-level write would let one
	// customer's admin resize infrastructure the rest depend on.
	LabsWarmPoolOverrides string

	// LabsImageProfiles maps a lab environment image to the name of the
	// ImageProfile (labs.ImageProfile) it should be classified as — parsed
	// from LABS_IMAGE_PROFILES, a comma-separated "image:profileName" list
	// (e.g. "mindforge/lab-docker:27:nested-docker,mindforge/lab-k8s:1.31:
	// nested-docker" — the image itself may contain its own ":" tag; only
	// the LAST colon in each entry separates the profile name). Unset/empty
	// means no image is classified: every lab runs with the platform's
	// normal --cap-drop ALL, no-new-privileges, no-added-capabilities
	// container; nothing about existing labs changes. Profile names are
	// resolved against a small in-code catalog (main.go) when the runtimes
	// are constructed — an unknown name is a fatal startup error there. Even
	// for a classified image, an elevated profile (e.g. "nested-docker")
	// only takes effect for an org whose lab_org_config.allowed_images
	// explicitly includes that image (see labs.Service.StartSession) —
	// operator config and org-plan gating both have to agree. See
	// docs/labs.md "Nested Docker labs" before mapping any image to the
	// "nested-docker" profile on a host that also runs Postgres/Redis/MinIO/
	// the backend (which already holds docker.sock) — a nested-Docker
	// container must be treated as potentially host-root and belongs on an
	// isolated lab host/node pool.
	LabsImageProfiles map[string]string
	// LabsNestedDockerRuntime, when set to "sysbox-runc", switches the Docker
	// runtime's nested-image containers to `--runtime sysbox-runc` (no added
	// capabilities at all) instead of the rootless-dind capability set. Only
	// takes effect if the host actually has sysbox-runc installed. Empty =
	// rootless-dind flags (the default, host-independent option).
	LabsNestedDockerRuntime string
	// LabsNestedDockerRuntimeClass sets the Kubernetes RuntimeClassName
	// (e.g. "sysbox-runc" or "kata-containers") for nested-image Pods. The
	// Kubernetes runtime has no equivalent of Docker's --cap-add flags, so a
	// nested-image lab on the kubernetes runtime REQUIRES this to be set —
	// KubernetesContainerService.startPod fails the session loudly rather
	// than approximate elevated capabilities on a shared node pool with no
	// RuntimeClass isolation.
	LabsNestedDockerRuntimeClass string

	// LabsImageRegistry, when set, is prepended ("<registry>/<image>") to a
	// lab environment image before the Kubernetes runtime pulls it — e.g.
	// "localhost:5000" (a local dev registry) or "ghcr.io/youruser". Content
	// frontmatter and LABS_IMAGE_PROFILES keep bare image names
	// (e.g. "mindforge/lab-k8s:1.31") so they stay identical across every
	// environment; only this value differs per deploy. Classification
	// against LabsImageProfiles happens on the bare name BEFORE this prefix
	// is applied, so profile mappings never need the registry either. Empty
	// (the default) leaves images bare, requiring them to already be present
	// wherever the runtime pulls from (e.g. imported into k3s's containerd
	// directly) — unchanged from before this setting existed. The Docker
	// runtime never uses this: it shares the same image store `docker build`
	// writes to, so a registry is never needed there.
	LabsImageRegistry string
	// LabsPidsLimit caps processes per lab container (LABS_PIDS_LIMIT).
	LabsPidsLimit int
	// LabsCleanRoomMaxConcurrent caps simultaneous clean-room grader sandboxes
	// per backend process (LABS_CLEANROOM_MAX_CONCURRENT, default 4; 2 on a
	// 4-CPU node). LAB_VERIFY_PARALLEL_PER_ORG must stay below it.
	LabsCleanRoomMaxConcurrent int
	// LabsValidationCPURequestPct / LabsValidationMemoryRequestPct set a
	// Kubernetes validation/clean-room pod's resource REQUESTS as a percentage
	// of its limits (LABS_VALIDATION_CPU_REQUEST_PCT, default 25;
	// LABS_VALIDATION_MEMORY_REQUEST_PCT, default 50). Below 100 the pod is
	// Burstable instead of Guaranteed: it schedules on a small node but is
	// among the first evicted under node memory pressure. Student session pods
	// keep requests == limits.
	LabsValidationCPURequestPct    int
	LabsValidationMemoryRequestPct int
	// LabsSessionCPURequestPct sets a student session / warm pod's CPU REQUEST as a
	// percentage of its CPU limit (LABS_SESSION_CPU_REQUEST_PCT, default 100). CPU is
	// compressible, so a lower value only lets more labs schedule on a small node (a
	// 2-CPU nested-docker lab beside other labs on 4 cores); memory stays fully reserved.
	LabsSessionCPURequestPct int
	// LabsGradeTimeout bounds one whole clean-room Check (sandbox start, seed,
	// every grade.sh mode) (LABS_GRADE_TIMEOUT). Must cover the slowest real
	// grader run on a loaded host, not the typical one.
	LabsGradeTimeout time.Duration
	// HTTPReadHeaderTimeout bounds reading request headers (HTTP_READ_HEADER_TIMEOUT).
	// Not a whole-request ReadTimeout: that one also cancels r.Context() mid-handler.
	HTTPReadHeaderTimeout time.Duration
	// MaxBodyBytes caps non-multipart request bodies (MAX_BODY_BYTES).
	MaxBodyBytes int64
	// AuthMaxBodyBytes caps bodies on the unauthenticated /api/auth routes
	// (AUTH_MAX_BODY_BYTES). Far below MaxBodyBytes: credentials are tiny, and
	// a caller that has not signed in yet gets no room to push megabytes.
	AuthMaxBodyBytes int64
	// LabsNetworkPerSession gives each lab container its own Docker network
	// (LABS_NETWORK_PER_SESSION); LabsNetworkInternal makes those networks
	// egress-less (LABS_NETWORK_INTERNAL); LabsProxyContainer is the labproxy
	// container joined to each (LABS_PROXY_CONTAINER).
	LabsNetworkPerSession bool
	LabsNetworkInternal   bool
	LabsProxyContainer    string
	// CaptureStorageQuotaBytes caps the stored capture uploads (images, PDFs)
	// per user (CAPTURE_STORAGE_QUOTA_BYTES); dismissing a capture frees its share.
	CaptureStorageQuotaBytes int64
	// LabsStorageQuotaEnabled adds --storage-opt size to direct-Docker lab
	// containers (LABS_STORAGE_QUOTA_ENABLED); needs overlay2 on XFS pquota.
	// Off by default here (local dev); the lab agent defaults it on.
	LabsStorageQuotaEnabled bool
	// LabsAgentURL, when set, routes the Docker runtime through the lab agent
	// on the separate lab host (LABS_AGENT_URL) over mTLS: LabsAgentCAFile
	// verifies the agent's server cert, LabsAgentCertFile/KeyFile are this
	// backend's client identity.
	LabsAgentURL      string
	LabsAgentCAFile   string
	LabsAgentCertFile string
	LabsAgentKeyFile  string

	// Object storage (MinIO / S3-compatible).
	// When MinioAccessKey is empty, avatar upload returns 503; other features unaffected.
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool
	// MinioPublicEndpoint/MinioPublicUseSSL build the URLs handed back to the
	// browser. They default to the internal values but must be overridden
	// whenever MinioEndpoint is a Docker-network-only hostname (e.g. "minio:9000")
	// that isn't resolvable outside the compose network.
	MinioPublicEndpoint string
	MinioPublicUseSSL   bool
	// MinioPrivateBucket holds objects that must NEVER be reachable by a
	// public-read bucket policy or a presigned URL (docs/debug-labs.md §B5's
	// storage note): lab-kind grader bundles, which contain hidden tests and
	// reference fixes, and workspace bundles, which the student's own
	// container reads via server-side stream-in, never a browser fetch. See
	// storage.PrivateStore / storage.NewPrivateMinioClient — a distinct
	// bucket from MinioBucket (whose EnsureBucket deliberately grants
	// anonymous s3:GetObject for browser-served assets like avatars).
	MinioPrivateBucket string

	// LLM provider (AI course generation and interview prep).
	// LLMProvider: "anthropic" | "gemini" | "disabled"
	// Fatal on startup if LLMProvider != "disabled" and LLMAPIKey is empty.
	LLMProvider string
	LLMAPIKey   string
	LLMModel    string
	LLMBaseURL  string
	LLMTimeout  time.Duration

	// Embeddings (semantic duplicate detection in the AI connector, mcpconnect/related.go): an
	// OpenAI-compatible POST {EmbedBaseURL}/embeddings. Disabled unless EMBED_BASE_URL is set, which then
	// requires EMBED_MODEL. EmbedDims 0 keeps the model's own vector size.
	EmbedBaseURL string
	EmbedAPIKey  string
	EmbedModel   string
	EmbedDims    int
	// Cosine thresholds: at or above EmbedDupThreshold an existing item is a duplicate (add_path_items
	// refuses it); at or above EmbedRelThreshold it is reported as related.
	EmbedDupThreshold float64
	EmbedRelThreshold float64

	// Nightly AI revision digest (internal/digest) cost control. Per-token
	// rates default to Gemini 2.5 Flash list pricing; at ~3k input + ~800
	// output tokens/digest that's ~$0.003/digest, so the budget defaults
	// below are a runaway guard (~170 digests of headroom per user), not
	// rationing — raise or lower per-deployment via env, no code change.
	LLMCostInputPerMTok          float64
	LLMCostOutputPerMTok         float64
	DigestUserMonthlyBudgetUSD   float64
	DigestGlobalMonthlyBudgetUSD float64

	// LLMPrices is a JSON object of per-model list prices in USD per million
	// tokens, {"<model prefix>": {"input": 3, "output": 15}}; a model not listed
	// is priced at LLMCostInputPerMTok / LLMCostOutputPerMTok. See aiusage.ParsePrices.
	LLMPrices string

	// AI evaluation worker pool (subjective question grading).
	EvalWorkerCount int
	EvalMaxRetries  int
	EvalJobTimeout  time.Duration
	EvalStuckAfter  time.Duration

	// Job management system (worker pool, orphan reaper, distributed leader).
	WorkerPoolSize          int
	WorkerHeartbeatInterval time.Duration
	WorkerDrainTimeout      time.Duration
	OrphanReaperInterval    time.Duration
	OrphanThreshold         time.Duration
	// Ops health checks (jobs/handlers/ops_health.go).
	OpsQueueStaleMinutes    int
	OpsBackupStaleHours     int // 0 disables the stale-backup alert
	OpsEmailDeadRatePercent int
	OpsEmailDeadMinSample   int

	SchedulerLeaderTTL   time.Duration
	SchedulerLeaderRenew time.Duration

	// Calendar reminder job — how far ahead of an event's starts_at the
	// reminder email fires. No per-event/per-user override yet.
	CalendarReminderLeadMinutes int

	// Retention windows in days for the retention.purge job (DPDP s.8(7)).
	// 0 disables purging that class. Sensitive classes default short; audit
	// trails default to at least the 180-day CERT-In log minimum.
	RetentionAuditDays            int
	RetentionAuthEventsDays       int
	RetentionAttemptEventsDays    int
	RetentionXPEventsDays         int
	RetentionLabAIDays            int
	RetentionMCPActionDays        int
	RetentionMCPConnectionDays    int
	RetentionPublicCandidatesDays int

	// Raw per-call AI usage rows are purged after RetentionAIUsageRawDays; the
	// daily rollup after RetentionAIUsageDailyDays.
	RetentionAIUsageRawDays   int
	RetentionAIUsageDailyDays int

	// Payments (course purchases). Each gateway is independently optional —
	// payments.Registry.FromConfig registers only the ones with a secret
	// key set, falling back to payments.StubProvider in non-production when
	// neither is configured. A gateway's webhook secret is required the
	// moment its secret key is set (enforced below) since a checkout that
	// can charge but never confirm is worse than one that's simply absent.
	// TurnstileSiteKey and TurnstileSecretKey enable the Cloudflare Turnstile CAPTCHA on
	// signup, login, forgot-password and access requests; both set or both empty (resolveCaptcha).
	// CaptchaBypassSecret is the optional shared secret the Next.js server sends
	// for its own server-to-server calls (demo login, admin password reset).
	TurnstileSiteKey      string
	TurnstileSecretKey    string
	CaptchaBypassSecret   string
	StripeSecretKey       string
	StripePublishableKey  string
	StripeWebhookSecret   string
	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string
	// PaymentsDefaultProvider selects which registered provider StartCheckout
	// uses when a request doesn't name one explicitly. Empty = whichever
	// provider happens to be registered first (fine when only one is
	// configured; set explicitly once both are).
	PaymentsDefaultProvider string
	// PaymentsCurrency is the single platform currency course prices are
	// charged in — course_purchases carries a currency column per row, but
	// nothing today lets a course price a currency other than this. Defaults
	// to INR. Every *_cents amount in the API is this currency's smallest
	// unit (paise for INR), which is also what both Stripe and Razorpay
	// expect on the wire, so amounts pass through to either gateway unscaled.
	PaymentsCurrency string
}

// Load reads all env vars, validates required/secure fields, and returns Config.
// Calls log.Fatal (via slog + os.Exit(1)) if any required constraint is violated.
func Load() *Config {
	cfg := &Config{
		Port:                getEnvDefault("PORT", "8080"),
		Env:                 getEnvDefault("ENV", "development"),
		AppVersion:          getEnvDefault("APP_VERSION", "dev"),
		AppCommit:           os.Getenv("APP_COMMIT"),
		AppBuild:            os.Getenv("APP_BUILD"),
		AppBuiltAt:          os.Getenv("APP_BUILT_AT"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		RedisURL:            os.Getenv("REDIS_URL"),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		LabTokenSecret:      os.Getenv("LAB_TOKEN_SECRET"),
		CookieSecret:        os.Getenv("COOKIE_SECRET"),
		PresenceIDSecret:    os.Getenv("PRESENCE_ID_SECRET"),
		EncryptionKey:       os.Getenv("ENCRYPTION_KEY"),
		DefaultOrgID:        os.Getenv("DEFAULT_ORG_ID"),
		FrontendURL:         getEnvDefault("FRONTEND_URL", "http://localhost:3000"),
		BackendURL:          getEnvDefault("BACKEND_URL", "http://localhost:8080"),
		GoogleClientID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		GitHubClientID:      os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret:  os.Getenv("GITHUB_CLIENT_SECRET"),
		SMTPHost:            getEnvDefault("SMTP_HOST", "localhost"),
		SMTPPort:            getEnvDefault("SMTP_PORT", "1025"),
		SMTPUser:            os.Getenv("SMTP_USER"),
		SMTPPass:            os.Getenv("SMTP_PASS"),
		EmailFrom:           getEnvDefault("EMAIL_FROM", "noreply@sadhaklab.in"),
		EmailFromName:       getEnvDefault("EMAIL_FROM_NAME", "MindForge"),
		BrevoAPIKey:         os.Getenv("BREVO_API_KEY"),
		BrevoWebhookSecret:  os.Getenv("BREVO_WEBHOOK_SECRET"),
		DevEmailAllowlist:   getEnvList("DEV_EMAIL_ALLOWLIST"),
		SignupMode:          getEnvDefault("SIGNUP_MODE", SignupModeOpen),
		SignupAllowedEmails: getEnvList("SIGNUP_ALLOWED_EMAILS"),
		SeedRemoteDevDB:     getEnvBool("DEV_SEED_REMOTE_DB", false),
		CORSExtraOrigins:    getEnvList("CORS_EXTRA_ORIGINS"),
	}

	// ENV is whitelisted rather than free-form. Every production safeguard —
	// the Secure cookie flag, sending real email instead of logging tokens,
	// suppressing account-enumeration detail — keys off IsProd(), so a typo
	// ("prod", "Production") silently ran the server in development mode with
	// verification and reset tokens exposed. Fail at startup instead.
	requireEnum("ENV", cfg.Env, "development", "staging", "production")
	requireEnum("SIGNUP_MODE", cfg.SignupMode, SignupModeOpen, SignupModeClosed)

	// Required non-empty string fields
	requireNonEmpty("DATABASE_URL", cfg.DatabaseURL)
	requireNonEmpty("REDIS_URL", cfg.RedisURL)

	// Required secret fields: non-empty, not a change_me placeholder, >= 32 bytes
	requireSecret("JWT_SECRET", cfg.JWTSecret)
	requireSecret("LAB_TOKEN_SECRET", cfg.LabTokenSecret)
	if cfg.LabTokenSecret == cfg.JWTSecret {
		slog.Error("LAB_TOKEN_SECRET must differ from JWT_SECRET")
		os.Exit(1)
	}
	requireSecret("COOKIE_SECRET", cfg.CookieSecret)
	requireSecret("ENCRYPTION_KEY", cfg.EncryptionKey)
	cfg.JWTSecretPrevious = os.Getenv("JWT_SECRET_PREVIOUS")
	cfg.EncryptionKeyPrevious = os.Getenv("ENCRYPTION_KEY_PREVIOUS")
	if cfg.JWTSecretPrevious != "" {
		requireSecret("JWT_SECRET_PREVIOUS", cfg.JWTSecretPrevious)
	}
	if cfg.EncryptionKeyPrevious != "" {
		requireSecret("ENCRYPTION_KEY_PREVIOUS", cfg.EncryptionKeyPrevious)
	}
	requireSecret("PRESENCE_ID_SECRET", cfg.PresenceIDSecret)
	cfg.DigestUnsubscribeSecret = os.Getenv("DIGEST_UNSUBSCRIBE_SECRET")
	requireSecret("DIGEST_UNSUBSCRIBE_SECRET", cfg.DigestUnsubscribeSecret)

	// WebAuthn RP identity derives from FrontendURL: RPID is the bare hostname
	// (no scheme/port — the spec calls this the "effective domain"), RPOrigin
	// is the full origin the browser's navigator.credentials call must match.
	if u, err := url.Parse(cfg.FrontendURL); err != nil || u.Hostname() == "" {
		slog.Error("invalid FRONTEND_URL for WebAuthn relying-party config", "value", cfg.FrontendURL)
		os.Exit(1)
	} else {
		cfg.WebAuthnRPID = u.Hostname()
		cfg.WebAuthnRPOrigin = u.Scheme + "://" + u.Host
	}
	cfg.WebAuthnRPDisplayName = getEnvDefault("WEBAUTHN_RP_DISPLAY_NAME", "MindForge")

	// Parse token TTLs
	cfg.AccessTokenTTL = parseDuration("ACCESS_TOKEN_TTL", "15m")
	cfg.RefreshTokenTTL = parseDuration("REFRESH_TOKEN_TTL", "720h")
	cfg.RefreshReuseGrace = parseDuration("REFRESH_REUSE_GRACE", "30s")
	cfg.EmailVerificationTTL = parseDuration("EMAIL_VERIFICATION_TTL", "24h")
	cfg.PasswordResetTTL = parseDuration("PASSWORD_RESET_TTL", "30m")

	cfg.PasswordBreachCheckEnabled = getEnvBool("PASSWORD_BREACH_CHECK_ENABLED", true)
	cfg.PasswordBreachAPIURL = getEnvDefault("PASSWORD_BREACH_API_URL", "https://api.pwnedpasswords.com/range/")
	cfg.PasswordBreachTimeout = parseDuration("PASSWORD_BREACH_TIMEOUT", "3s")

	// Parse rate limit config
	cfg.AuthRateLimitMax = getEnvInt("AUTH_RATE_LIMIT_MAX", 10)
	cfg.MFAFailMax = getEnvInt("MFA_FAIL_MAX", 10)
	cfg.Workspace = WorkspaceLimits{
		CreatePerUserDay:         getEnvInt("WORKSPACE_CREATE_PER_USER_DAY", 10),
		PublicViewPerIPMinute:    getEnvInt("WORKSPACE_PUBLIC_VIEW_PER_IP_MINUTE", 60),
		InterestPerIPHour:        getEnvInt("WORKSPACE_INTEREST_PER_IP_HOUR", 5),
		InterestPerEmailDay:      getEnvInt("WORKSPACE_INTEREST_PER_EMAIL_DAY", 20),
		InterestPerProjectDay:    getEnvInt("WORKSPACE_INTEREST_PER_PROJECT_DAY", 200),
		RotateTokenPerHour:       getEnvInt("WORKSPACE_ROTATE_TOKEN_PER_HOUR", 10),
		AcceptPerProjectDay:      getEnvInt("WORKSPACE_ACCEPT_PER_PROJECT_DAY", 50),
		SimilarPerUserMinute:     getEnvInt("WORKSPACE_SIMILAR_PER_USER_MINUTE", 30),
		AIPerProjectDay:          getEnvInt("WORKSPACE_AI_PER_PROJECT_DAY", 50),
		AssigneeSuggestPerMinute: getEnvInt("WORKSPACE_ASSIGNEE_SUGGEST_PER_MINUTE", 1),
		SummaryRegenPerDay:       getEnvInt("WORKSPACE_SUMMARY_REGEN_PER_DAY", 3),
		ExportPerUserHour:        getEnvInt("WORKSPACE_EXPORT_PER_USER_HOUR", 10),
		HandoffPerProjectDay:     getEnvInt("WORKSPACE_HANDOFF_PER_PROJECT_DAY", 5),
	}
	cfg.EmailBreakerThreshold = getEnvInt("EMAIL_BREAKER_THRESHOLD", 5)
	cfg.EmailBreakerCooldown = parseDuration("EMAIL_BREAKER_COOLDOWN", "2m")
	cfg.EmailThrottleBackoff = parseDuration("EMAIL_THROTTLE_BACKOFF", "5m")
	cfg.EmailOrgMaxPerMinute = getEnvInt("EMAIL_ORG_MAX_PER_MINUTE", 60)
	cfg.EmailOrgMaxPerDay = getEnvInt("EMAIL_ORG_MAX_PER_DAY", 2000)
	cfg.InviteSendDelay = parseDuration("INVITE_SEND_DELAY", "200ms")
	cfg.AuthRateLimitWindow = parseDuration("AUTH_RATE_LIMIT_WINDOW", "1m")
	cfg.PublicRateLimitMax = getEnvInt("PUBLIC_RATE_LIMIT_MAX", 120)
	cfg.PublicRateLimitWindow = parseDuration("PUBLIC_RATE_LIMIT_WINDOW", "1m")
	cfg.PublicMCPRateLimitMax = getEnvInt("PUBLIC_MCP_RATE_LIMIT_MAX", 600)
	cfg.OAuthRegisterRateLimitMax = getEnvInt("OAUTH_REGISTER_RATE_LIMIT_MAX", 10)
	cfg.OAuthRegisterRateLimitWindow = parseDuration("OAUTH_REGISTER_RATE_LIMIT_WINDOW", "1h")
	cfg.UserRateLimitMax = getEnvInt("USER_RATE_LIMIT_MAX", 600)
	cfg.UserRateLimitWindow = parseDuration("USER_RATE_LIMIT_WINDOW", "1m")
	cfg.MetricsToken = os.Getenv("METRICS_TOKEN")
	cfg.PaymentReconcileStaleMinutes = getEnvInt("PAYMENT_RECONCILE_STALE_MINUTES", 30)
	cfg.LLMUserMaxPerHour = getEnvInt("LLM_USER_MAX_PER_HOUR", 60)
	cfg.LLMUserMaxPerDay = getEnvInt("LLM_USER_MAX_PER_DAY", 300)
	cfg.CouponRateLimitMax = getEnvInt("COUPON_RATE_LIMIT_MAX", 10)
	cfg.CouponRateLimitWindow = parseDuration("COUPON_RATE_LIMIT_WINDOW", "1m")
	cfg.AnalyticsRateLimitMax = getEnvInt("ANALYTICS_RATE_LIMIT_MAX", 60)
	cfg.AnalyticsRateLimitWindow = parseDuration("ANALYTICS_RATE_LIMIT_WINDOW", "1m")
	cfg.LabAuthorDraftRateMax = getEnvInt("LABAUTHOR_DRAFT_RATE_MAX", 10)
	cfg.LabAuthorDraftRateWindow = parseDuration("LABAUTHOR_DRAFT_RATE_WINDOW", "1h")
	cfg.LabBuildsPerUserDay = getEnvInt("LAB_BUILDS_PER_USER_DAY", 10)
	cfg.LabVerifyParallelPerOrg = getEnvInt("LAB_VERIFY_PARALLEL_PER_ORG", 2) // must stay below LABS_CLEANROOM_MAX_CONCURRENT or builds starve student Checks
	cfg.LabBuildValidatePodsMax = getEnvInt("LAB_BUILD_VALIDATE_PODS_MAX", 2)
	cfg.LabBuildDeadline = parseDuration("LAB_BUILD_DEADLINE", "6h")
	cfg.LabsPodUnschedulableGrace = parseDuration("LABS_POD_UNSCHEDULABLE_GRACE", "60s")
	cfg.LabsSessionUnschedulableGrace = parseDuration("LABS_SESSION_UNSCHEDULABLE_GRACE", "0s")

	// Defaults to the RFC 1918 / loopback ranges, which covers the normal
	// deployment where the Next.js server and an ingress proxy share a private
	// network with this service. Set explicitly when the proxy is elsewhere.
	cfg.TrustedProxyCIDRs = getEnvCIDRs("TRUSTED_PROXY_CIDRS",
		"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16")

	// Code execution (optional — coding grading degrades gracefully when unset)
	cfg.PistonURL = strings.TrimRight(os.Getenv("PISTON_URL"), "/")
	cfg.PistonTimeout = parseDuration("PISTON_TIMEOUT", "30s")
	cfg.LabSnippetDailyLimit = getEnvInt("LABS_SNIPPET_DAILY_LIMIT", 200)
	cfg.LabsFreePoolMaxConcurrent = getEnvInt("LABS_FREE_POOL_MAX_CONCURRENT", 30)
	cfg.LabsHostMonthlyCostPaise = int64(getEnvInt("LABS_HOST_MONTHLY_COST_PAISE", 0))
	cfg.Judge0URL = strings.TrimRight(os.Getenv("JUDGE0_URL"), "/")
	cfg.Judge0Token = os.Getenv("JUDGE0_TOKEN")
	cfg.Judge0Timeout = parseDuration("JUDGE0_TIMEOUT", "30s")

	cfg.LabsRuntime = getEnvDefault("LABS_RUNTIME", "docker")
	cfg.LabsK8sNamespace = getEnvDefault("LABS_K8S_NAMESPACE", "mindforge-labs")
	cfg.LabsWarmPoolGlobalMax = getEnvInt("LABS_WARM_POOL_GLOBAL_MAX", 20)
	cfg.LabsWarmPoolOverrides = os.Getenv("LABS_WARM_POOL_OVERRIDES")
	cfg.LabsImageProfiles = getEnvImageProfiles("LABS_IMAGE_PROFILES")
	cfg.LabsNestedDockerRuntime = os.Getenv("LABS_NESTED_DOCKER_RUNTIME")
	cfg.LabsNestedDockerRuntimeClass = os.Getenv("LABS_NESTED_DOCKER_RUNTIME_CLASS")
	cfg.LabsImageRegistry = os.Getenv("LABS_IMAGE_REGISTRY")
	cfg.LabsPidsLimit = getEnvInt("LABS_PIDS_LIMIT", 512)
	cfg.LabsCleanRoomMaxConcurrent = getEnvInt("LABS_CLEANROOM_MAX_CONCURRENT", 4)
	cfg.LabsValidationCPURequestPct = getEnvInt("LABS_VALIDATION_CPU_REQUEST_PCT", 25)
	cfg.LabsValidationMemoryRequestPct = getEnvInt("LABS_VALIDATION_MEMORY_REQUEST_PCT", 50)
	cfg.LabsSessionCPURequestPct = getEnvInt("LABS_SESSION_CPU_REQUEST_PCT", 100)
	if cfg.LabsCleanRoomMaxConcurrent < 1 {
		slog.Error("LABS_CLEANROOM_MAX_CONCURRENT must be at least 1", "value", cfg.LabsCleanRoomMaxConcurrent)
		os.Exit(1)
	}
	for key, pct := range map[string]int{"LABS_VALIDATION_CPU_REQUEST_PCT": cfg.LabsValidationCPURequestPct,
		"LABS_VALIDATION_MEMORY_REQUEST_PCT": cfg.LabsValidationMemoryRequestPct,
		"LABS_SESSION_CPU_REQUEST_PCT":       cfg.LabsSessionCPURequestPct} {
		if pct < 1 || pct > 100 {
			slog.Error(key+" must be between 1 and 100", "value", pct)
			os.Exit(1)
		}
	}
	cfg.LabsGradeTimeout = parseDuration("LABS_GRADE_TIMEOUT", "4m")
	cfg.HTTPReadHeaderTimeout = parseDuration("HTTP_READ_HEADER_TIMEOUT", "15s")
	cfg.MaxBodyBytes = int64(getEnvInt("MAX_BODY_BYTES", 8<<20))
	cfg.AuthMaxBodyBytes = int64(getEnvInt("AUTH_MAX_BODY_BYTES", 16<<10))
	cfg.LabsNetworkPerSession = getEnvBool("LABS_NETWORK_PER_SESSION", true)
	cfg.LabsNetworkInternal = getEnvBool("LABS_NETWORK_INTERNAL", false)
	cfg.LabsProxyContainer = os.Getenv("LABS_PROXY_CONTAINER")
	cfg.CaptureStorageQuotaBytes = int64(getEnvInt("CAPTURE_STORAGE_QUOTA_BYTES", 500<<20))
	cfg.LabsStorageQuotaEnabled = getEnvBool("LABS_STORAGE_QUOTA_ENABLED", false)
	cfg.LabsAgentURL = strings.TrimRight(os.Getenv("LABS_AGENT_URL"), "/")
	cfg.LabsAgentCAFile = os.Getenv("LABS_AGENT_CA_FILE")
	cfg.LabsAgentCertFile = os.Getenv("LABS_AGENT_CERT_FILE")
	cfg.LabsAgentKeyFile = os.Getenv("LABS_AGENT_KEY_FILE")

	applyMinioEnv(cfg)
	if cfg.Env == "production" {
		validateProduction(cfg)
	}

	cfg.LLMProvider = getEnvDefault("LLM_PROVIDER", "disabled")
	cfg.LLMAPIKey = os.Getenv("LLM_API_KEY")
	cfg.LLMModel = getEnvDefault("LLM_MODEL", "claude-sonnet-4-6")
	cfg.LLMBaseURL = os.Getenv("LLM_BASE_URL")
	cfg.LLMTimeout = parseDuration("LLM_TIMEOUT", "30s")

	if cfg.LLMProvider != "disabled" && cfg.LLMAPIKey == "" {
		slog.Error("LLM_API_KEY is required when LLM_PROVIDER is not 'disabled'")
		os.Exit(1)
	}

	cfg.EmbedBaseURL = os.Getenv("EMBED_BASE_URL")
	cfg.EmbedAPIKey = os.Getenv("EMBED_API_KEY")
	cfg.EmbedModel = os.Getenv("EMBED_MODEL")
	cfg.EmbedDims = getEnvInt("EMBED_DIMS", 0)
	// ponytail: 0.88 / 0.78 are uncalibrated starting points; tune per embedding model from real hits.
	cfg.EmbedDupThreshold = getEnvFloat("EMBED_DUP_THRESHOLD", 0.88)
	cfg.EmbedRelThreshold = getEnvFloat("EMBED_RELATED_THRESHOLD", 0.78)
	if cfg.EmbedBaseURL != "" && cfg.EmbedModel == "" {
		slog.Error("EMBED_MODEL is required when EMBED_BASE_URL is set")
		os.Exit(1)
	}
	if cfg.EmbedDims < 0 || cfg.EmbedRelThreshold <= 0 || cfg.EmbedRelThreshold > cfg.EmbedDupThreshold || cfg.EmbedDupThreshold > 1 {
		slog.Error("embedding config invalid: need EMBED_DIMS >= 0 and 0 < EMBED_RELATED_THRESHOLD <= EMBED_DUP_THRESHOLD <= 1",
			"dims", cfg.EmbedDims, "related", cfg.EmbedRelThreshold, "dup", cfg.EmbedDupThreshold)
		os.Exit(1)
	}

	cfg.LLMCostInputPerMTok = getEnvFloat("LLM_COST_INPUT_PER_MTOK", 0.30)
	cfg.LLMCostOutputPerMTok = getEnvFloat("LLM_COST_OUTPUT_PER_MTOK", 2.50)
	cfg.LLMPrices = os.Getenv("LLM_PRICES")
	cfg.DigestUserMonthlyBudgetUSD = getEnvFloat("DIGEST_USER_MONTHLY_BUDGET_USD", 0.50)
	cfg.DigestGlobalMonthlyBudgetUSD = getEnvFloat("DIGEST_GLOBAL_MONTHLY_BUDGET_USD", 50.00)

	cfg.EvalWorkerCount = getEnvInt("EVAL_WORKER_COUNT", 3)
	cfg.EvalMaxRetries = getEnvInt("EVAL_MAX_RETRIES", 3)
	cfg.EvalJobTimeout = parseDuration("EVAL_JOB_TIMEOUT", "8m")
	cfg.EvalStuckAfter = parseDuration("EVAL_STUCK_AFTER", "10m")

	cfg.WorkerPoolSize = getEnvInt("WORKER_POOL_SIZE", 10)
	cfg.WorkerHeartbeatInterval = parseDuration("WORKER_HEARTBEAT_INTERVAL", "15s")
	cfg.WorkerDrainTimeout = parseDuration("WORKER_DRAIN_TIMEOUT", "30s")
	cfg.OrphanReaperInterval = parseDuration("ORPHAN_REAPER_INTERVAL", "30s")
	cfg.OrphanThreshold = parseDuration("ORPHAN_THRESHOLD", "60s")
	cfg.OpsQueueStaleMinutes = getEnvInt("OPS_QUEUE_STALE_MINUTES", 15)
	cfg.OpsBackupStaleHours = getEnvInt("OPS_BACKUP_STALE_HOURS", 0)
	cfg.OpsEmailDeadRatePercent = getEnvInt("OPS_EMAIL_DEAD_RATE_PERCENT", 50)
	cfg.OpsEmailDeadMinSample = getEnvInt("OPS_EMAIL_DEAD_MIN_SAMPLE", 5)
	cfg.SchedulerLeaderTTL = parseDuration("SCHEDULER_LEADER_TTL", "30s")
	cfg.SchedulerLeaderRenew = parseDuration("SCHEDULER_LEADER_RENEW", "10s")

	cfg.CalendarReminderLeadMinutes = getEnvInt("CALENDAR_REMINDER_LEAD_MINUTES", 30)

	cfg.RetentionAuditDays = getEnvInt("RETENTION_AUDIT_DAYS", 730)
	cfg.RetentionAuthEventsDays = getEnvInt("RETENTION_AUTH_EVENTS_DAYS", 365)
	cfg.RetentionAttemptEventsDays = getEnvInt("RETENTION_ATTEMPT_EVENTS_DAYS", 730)
	cfg.RetentionXPEventsDays = getEnvInt("RETENTION_XP_EVENTS_DAYS", 730)
	cfg.RetentionLabAIDays = getEnvInt("RETENTION_LAB_AI_DAYS", 180)
	cfg.RetentionAIUsageRawDays = getEnvInt("RETENTION_AI_USAGE_RAW_DAYS", 30)
	cfg.RetentionAIUsageDailyDays = getEnvInt("RETENTION_AI_USAGE_DAILY_DAYS", 730)
	cfg.RetentionMCPActionDays = getEnvInt("RETENTION_MCP_ACTION_DAYS", 180)
	cfg.RetentionMCPConnectionDays = getEnvInt("RETENTION_MCP_CONNECTION_DAYS", 90)
	cfg.RetentionPublicCandidatesDays = getEnvInt("RETENTION_PUBLIC_CANDIDATES_DAYS", 180)

	cfg.MCPPublicURL = getEnvDefault("MCP_PUBLIC_URL", cfg.BackendURL)

	cfg.CaptchaBypassSecret = os.Getenv("CAPTCHA_BYPASS_SECRET")
	captchaDisabled := getEnvDefault("CAPTCHA_DISABLED", "false") == "true"
	var captchaErr error
	cfg.TurnstileSiteKey, cfg.TurnstileSecretKey, captchaErr = resolveCaptcha(
		cfg.IsProd(), captchaDisabled, os.Getenv("TURNSTILE_SITE_KEY"), os.Getenv("TURNSTILE_SECRET_KEY"))
	if captchaErr != nil {
		slog.Error(captchaErr.Error())
		os.Exit(1)
	}
	if cfg.IsProd() && captchaDisabled {
		slog.Warn("CAPTCHA_DISABLED=true: signup, login, forgot-password and access requests have no CAPTCHA")
	}

	cfg.StripeSecretKey = os.Getenv("STRIPE_SECRET_KEY")
	cfg.StripePublishableKey = os.Getenv("STRIPE_PUBLISHABLE_KEY")
	cfg.StripeWebhookSecret = os.Getenv("STRIPE_WEBHOOK_SECRET")
	cfg.RazorpayKeyID = os.Getenv("RAZORPAY_KEY_ID")
	cfg.RazorpayKeySecret = os.Getenv("RAZORPAY_KEY_SECRET")
	cfg.RazorpayWebhookSecret = os.Getenv("RAZORPAY_WEBHOOK_SECRET")
	cfg.PaymentsDefaultProvider = os.Getenv("PAYMENTS_DEFAULT_PROVIDER")
	cfg.PaymentsCurrency = getEnvDefault("PAYMENTS_CURRENCY", "INR")

	// A gateway that can take money but never confirm it is worse than one
	// that's simply not configured — fail startup rather than let that ship.
	if cfg.StripeSecretKey != "" && cfg.StripeWebhookSecret == "" {
		slog.Error("STRIPE_WEBHOOK_SECRET is required when STRIPE_SECRET_KEY is set")
		os.Exit(1)
	}
	if cfg.RazorpayKeyID != "" && cfg.RazorpayWebhookSecret == "" {
		slog.Error("RAZORPAY_WEBHOOK_SECRET is required when RAZORPAY_KEY_ID is set")
		os.Exit(1)
	}

	// SMTP_HOST defaults to the local dev relay (Mailpit) when unset. That's
	// convenient locally but dangerous in prod: a missing env var doesn't fail
	// startup, it silently points every send at a relay that doesn't exist —
	// the failure only surfaces later, per-job, after retries are exhausted.
	if cfg.IsProd() && cfg.SMTPHost == "localhost" {
		slog.Error("SMTP_HOST is required in production (currently unset, defaulting to the local dev relay)")
		os.Exit(1)
	}

	return cfg
}

// IsProd returns true for every deployed environment — that is, anything other
// than a developer's local stack. It is deliberately written as "not
// development" rather than "== production" so that an environment name this
// build does not recognise fails *closed* (secure cookies on, real email, no
// token echoing). Load() already whitelists ENV, so the only way to reach here
// with an unexpected value is a new environment name added without updating
// requireEnum — and that must not silently disable the production safeguards.
func (c *Config) PasswordPolicy() pwpolicy.Policy {
	return pwpolicy.Policy{BreachCheck: c.PasswordBreachCheckEnabled, BreachAPI: c.PasswordBreachAPIURL, Timeout: c.PasswordBreachTimeout, UserAgent: "MindForge-Auth"}
}

func (c *Config) Captcha() captcha.Config {
	return captcha.Config{SecretKey: c.TurnstileSecretKey, BypassSecret: c.CaptchaBypassSecret}
}

func (c *Config) IsProd() bool {
	return c.Env != "development"
}

// IsLocalDev reports whether this is a local developer stack, where auth tokens
// may be logged to stdout in place of sending mail. Distinct from !IsProd() so
// the two concerns cannot drift apart again.
func (c *Config) IsLocalDev() bool {
	return c.Env == "development"
}

// localDBHosts are the only DATABASE_URL hosts dev fixtures may be seeded into:
// loopback, or the compose Postgres service. Local dev can point at the shared
// Neon database, and ENV=development alone must not seed fixtures into it.
var localDBHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true, "postgres": true}

const (
	SignupModeOpen   = "open"
	SignupModeClosed = "closed"
)

// SignupAllowlisted reports whether email is in SIGNUP_ALLOWED_EMAILS, which
// may create an account even while sign-ups are closed. A pending invite also
// admits an email; that needs the database, see auth.CanCreateAccount.
func (c *Config) SignupAllowlisted(email string) bool {
	for _, allowed := range c.SignupAllowedEmails {
		if strings.EqualFold(allowed, email) {
			return true
		}
	}
	return false
}

// ShouldSeedDev reports whether dev fixtures load at startup: development only,
// into a local database, or into a remote one only when DEV_SEED_REMOTE_DB is
// set. The fixtures create accounts with a published password, so a deployed
// environment must never match.
func (c *Config) ShouldSeedDev() bool {
	return !c.IsProd() && (c.IsLocalDB() || c.SeedRemoteDevDB)
}

// IsLocalDB reports whether DATABASE_URL points at a local Postgres. Fails
// closed: an unparseable URL counts as remote.
func (c *Config) IsLocalDB() bool {
	u, err := url.Parse(c.DatabaseURL)
	return err == nil && localDBHosts[u.Hostname()]
}

// ShouldSendRealEmail reports whether an email to `to` should actually be
// delivered rather than logged to stdout ("DEV EMAIL: ..."). Always true
// outside local dev. Inside local dev, true only when `to` is in
// DevEmailAllowlist — so a developer can verify real delivery against their
// own inbox (e.g. testing SMTP config) without every seed/fake account's
// auth email silently attempting delivery to an address nobody reads.
func (c *Config) ShouldSendRealEmail(to string) bool {
	if !c.IsLocalDev() {
		return true
	}
	for _, allowed := range c.DevEmailAllowlist {
		if strings.EqualFold(allowed, to) {
			return true
		}
	}
	return false
}

// EmailFromHeader renders the RFC 5322 "From:" header value — display name
// plus address, properly quoted/escaped. The bare EmailFrom address is used
// separately as the SMTP envelope sender (MAIL FROM), which does not accept
// the "Name <addr>" form.
func (c *Config) EmailFromHeader() string {
	return (&mail.Address{Name: c.EmailFromName, Address: c.EmailFrom}).String()
}

// ─── helpers ──────────────────────────────────────────────────────────────────

// applyMinioEnv fills the object-store fields from the MINIO_* environment.
func applyMinioEnv(cfg *Config) {
	cfg.MinioEndpoint = getEnvDefault("MINIO_ENDPOINT", "localhost:9000")
	cfg.MinioAccessKey = os.Getenv("MINIO_ACCESS_KEY")
	cfg.MinioSecretKey = os.Getenv("MINIO_SECRET_KEY")
	cfg.MinioBucket = getEnvDefault("MINIO_BUCKET", "mindforge")
	cfg.MinioUseSSL = os.Getenv("MINIO_USE_SSL") == "true"
	cfg.MinioPublicEndpoint = getEnvDefault("MINIO_PUBLIC_ENDPOINT", cfg.MinioEndpoint)
	if v := os.Getenv("MINIO_PUBLIC_USE_SSL"); v != "" {
		cfg.MinioPublicUseSSL = v == "true"
	} else {
		cfg.MinioPublicUseSSL = cfg.MinioUseSSL
	}
	cfg.MinioPrivateBucket = getEnvDefault("MINIO_PRIVATE_BUCKET", cfg.MinioBucket+"-private")
}

// LoadMinioOnly returns a Config with only the object-store fields populated,
// for CLI tools (coursegen blocks sync) that need the private bundle store but
// none of the server's other required configuration (Load exits the process
// when a server-only variable is missing).
func LoadMinioOnly() *Config {
	cfg := &Config{}
	applyMinioEnv(cfg)
	return cfg
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requireNonEmpty(key, value string) {
	if value == "" {
		slog.Error("required env var is not set", "key", key)
		os.Exit(1)
	}
}

// getEnvCIDRs parses a comma-separated CIDR list, falling back to defaults when
// unset. Fatal on a malformed entry so a typo cannot silently shrink the set of
// proxies whose forwarding headers are trusted.
func getEnvCIDRs(key string, defaults ...string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaults
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(part); err != nil {
			slog.Error("invalid CIDR in env var", "key", key, "entry", part, "error", err)
			os.Exit(1)
		}
		out = append(out, part)
	}
	return out
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		slog.Error("invalid bool env var", "key", key, "value", raw, "error", err)
		os.Exit(1)
	}
	return v
}

func requireEnum(key, value string, allowed ...string) {
	for _, a := range allowed {
		if value == a {
			return
		}
	}
	slog.Error("env var has an unrecognised value",
		"key", key, "value", value, "allowed", strings.Join(allowed, ", "))
	os.Exit(1)
}

func requireSecret(key, value string) {
	if value == "" {
		slog.Error("required secret env var is not set", "key", key)
		os.Exit(1)
	}
	if strings.HasPrefix(strings.ToLower(value), "change_me") {
		slog.Error("secret env var still has placeholder value — replace before running", "key", key)
		os.Exit(1)
	}
	if len(value) < 32 {
		slog.Error(fmt.Sprintf("secret env var must be at least 32 bytes (got %d)", len(value)), "key", key)
		os.Exit(1)
	}
}

// validateProduction rejects the development defaults and shared secrets that
// must never reach a production deployment. Called after the per-secret checks.
func validateProduction(cfg *Config) {
	for key, value := range map[string]string{
		"FRONTEND_URL":   cfg.FrontendURL,
		"BACKEND_URL":    cfg.BackendURL,
		"MINIO_ENDPOINT": cfg.MinioEndpoint,
	} {
		if strings.Contains(value, "localhost") || strings.Contains(value, "127.0.0.1") {
			slog.Error("production config still points at localhost", "key", key, "value", value)
			os.Exit(1)
		}
	}
	requireNonEmpty("MINIO_ACCESS_KEY", cfg.MinioAccessKey)
	requireNonEmpty("MINIO_SECRET_KEY", cfg.MinioSecretKey)

	seen := map[string]string{}
	for key, value := range map[string]string{
		"JWT_SECRET":                cfg.JWTSecret,
		"LAB_TOKEN_SECRET":          cfg.LabTokenSecret,
		"COOKIE_SECRET":             cfg.CookieSecret,
		"ENCRYPTION_KEY":            cfg.EncryptionKey,
		"PRESENCE_ID_SECRET":        cfg.PresenceIDSecret,
		"DIGEST_UNSUBSCRIBE_SECRET": cfg.DigestUnsubscribeSecret,
	} {
		if other, dup := seen[value]; dup {
			slog.Error("secrets must be distinct in production", "keys", key+" and "+other)
			os.Exit(1)
		}
		seen[value] = key
	}
}

func parseDuration(key, defaultVal string) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		raw = defaultVal
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		slog.Error("invalid duration env var", "key", key, "value", raw, "error", err)
		os.Exit(1)
	}
	return d
}

func getEnvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		slog.Error("invalid int env var", "key", key, "value", raw, "error", err)
		os.Exit(1)
	}
	return v
}

// getEnvList parses a comma-separated env var into a trimmed, non-empty-entry
// slice. No entry-shape validation (unlike getEnvCIDRs) — callers like
// DevEmailAllowlist just need plain strings compared case-insensitively.
func getEnvList(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, part)
	}
	return out
}

func getEnvFloat(key string, fallback float64) float64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		slog.Error("invalid float env var", "key", key, "value", raw, "error", err)
		os.Exit(1)
	}
	return v
}

// getEnvImageProfiles parses a comma-separated "image:profileName" list
// (LABS_IMAGE_PROFILES) into image -> profile name. Each entry is split on
// its LAST colon, not the first, since the image itself commonly contains
// its own ":" tag (e.g. "mindforge/lab-docker:27:nested-docker" splits into
// image "mindforge/lab-docker:27" and profile name "nested-docker"). Unset
// or empty returns nil — callers that check len(...) > 0 to gate a feature
// behave identically either way, but nil more honestly represents "not
// configured". Fatal on a malformed entry (no colon, or a colon at either
// edge) so a typo'd env var fails loudly at startup instead of silently
// leaving an image unclassified.
func getEnvImageProfiles(key string) map[string]string {
	out, err := ParseImageProfiles(os.Getenv(key))
	if err != nil {
		slog.Error("invalid env var", "key", key, "error", err)
		os.Exit(1)
	}
	return out
}

// ParseImageProfiles parses the LABS_IMAGE_PROFILES format; also used by the
// lab agent, which has no full Config.
func ParseImageProfiles(raw string) (map[string]string, error) {
	if raw == "" {
		return nil, nil
	}
	out := make(map[string]string)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		i := strings.LastIndex(part, ":")
		if i <= 0 || i == len(part)-1 {
			return nil, fmt.Errorf("config.ParseImageProfiles: entry %q is not image:profileName", part)
		}
		out[part[:i]] = part[i+1:]
	}
	return out, nil
}

// WorkspaceLimits are the Project Workspace rate limits, all overridable via
// WORKSPACE_* env vars.
type WorkspaceLimits struct {
	CreatePerUserDay         int
	PublicViewPerIPMinute    int
	InterestPerIPHour        int
	InterestPerEmailDay      int
	InterestPerProjectDay    int
	RotateTokenPerHour       int
	AcceptPerProjectDay      int
	SimilarPerUserMinute     int
	AIPerProjectDay          int
	AssigneeSuggestPerMinute int
	SummaryRegenPerDay       int
	ExportPerUserHour        int
	HandoffPerProjectDay     int
}
