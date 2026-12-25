package config

import (
	"encoding/base64"
	"errors"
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
	"github.com/nayanjaiswal1/kit/storage"
)

type Config struct {
	Port string
	Env  string

	AppVersion string

	AppCommit string
	AppBuild  string

	AppBuiltAt string

	TrustedProxyCIDRs     []string
	TrustedClientIPHeader string
	TrustedCountryHeader  string
	GeoUnknownClosed      bool

	DatabaseURL string
	RedisURL    string

	JWTSecret string

	LabTokenSecret string
	CookieSecret   string
	EncryptionKey  string

	JWTSecretPrevious     string
	EncryptionKeyPrevious string

	PresenceIDSecret string

	DigestUnsubscribeSecret string

	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string

	PasswordBreachCheckEnabled bool
	PasswordBreachAPIURL       string
	PasswordBreachTimeout      time.Duration

	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	RefreshReuseGrace    time.Duration
	EmailVerificationTTL time.Duration
	PasswordResetTTL     time.Duration

	DefaultOrgID string

	FrontendURL string
	BackendURL  string

	CORSExtraOrigins []string

	MCPPublicURL string

	WebAuthnRPID          string
	WebAuthnRPOrigin      string
	WebAuthnRPDisplayName string

	GoogleMeetClientID     string
	GoogleMeetClientSecret string
	ZoomClientID           string
	ZoomClientSecret       string

	GoogleClientID     string
	GoogleClientSecret string
	GitHubClientID     string
	GitHubClientSecret string

	LinkedInClientID     string
	LinkedInClientSecret string

	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPPass      string
	EmailFrom     string
	EmailFromName string

	BrevoAPIKey string

	BrevoWebhookSecret string
	PostHogAPIKey      string
	PostHogHost        string

	DevEmailAllowlist []string

	SignupMode          string
	SignupAllowedEmails []string

	SeedRemoteDevDB bool

	EmailBreakerThreshold int
	EmailBreakerCooldown  time.Duration
	EmailThrottleBackoff  time.Duration
	EmailOrgMaxPerMinute  int
	EmailOrgMaxPerDay     int
	InviteSendDelay       time.Duration

	Workspace           WorkspaceLimits
	AuthRateLimitMax    int
	AuthRateLimitWindow time.Duration

	MFAFailMax int

	PublicRateLimitMax    int
	PublicRateLimitWindow time.Duration

	PublicMCPRateLimitMax        int
	OAuthRegisterRateLimitMax    int
	OAuthRegisterRateLimitWindow time.Duration
	UserRateLimitMax             int
	UserRateLimitWindow          time.Duration
	LLMUserMaxPerHour            int
	LLMUserMaxPerDay             int

	MetricsToken string

	PaymentReconcileStaleMinutes int

	CouponRateLimitMax    int
	CouponRateLimitWindow time.Duration

	AnalyticsRateLimitMax    int
	AnalyticsRateLimitWindow time.Duration

	LabAuthorDraftRateMax    int
	LabAuthorDraftRateWindow time.Duration

	LabBuildsPerUserDay     int
	LabVerifyParallelPerOrg int

	LabBuildValidatePodsMax int

	LabBuildDeadline time.Duration

	LabsPodUnschedulableGrace time.Duration

	LabsSessionUnschedulableGrace time.Duration

	PistonURL     string
	PistonTimeout time.Duration

	LabSnippetDailyLimit int

	LabsFreePoolMaxConcurrent int

	LabsHostMonthlyCostPaise int64
	Judge0URL                string
	Judge0Token              string
	Judge0Timeout            time.Duration
	SimilarityThreshold      float64

	LabsRuntime      string
	LabsK8sNamespace string

	LabsWarmPoolGlobalMax int

	LabsWarmPoolOverrides string

	LabsImageProfiles map[string]string

	LabsNestedDockerRuntime string

	LabsNestedDockerRuntimeClass string

	LabsImageRegistry string

	LabsPidsLimit int

	LabsCleanRoomMaxConcurrent int

	LabsValidationCPURequestPct    int
	LabsValidationMemoryRequestPct int

	LabsSessionCPURequestPct int

	LabsGradeTimeout time.Duration

	HTTPReadHeaderTimeout time.Duration

	MaxBodyBytes int64

	AuthMaxBodyBytes int64

	LabsNetworkPerSession bool
	LabsNetworkInternal   bool
	LabsProxyContainer    string

	CaptureStorageQuotaBytes int64

	LabsStorageQuotaEnabled bool

	LabsAgentURL      string
	LabsAgentCAFile   string
	LabsAgentCertFile string
	LabsAgentKeyFile  string

	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool

	MinioPublicEndpoint string
	MinioPublicUseSSL   bool

	MinioPrivateBucket  string
	VideoMaxUploadBytes int64

	LLMProvider string
	LLMAPIKey   string
	LLMModel    string
	LLMBaseURL  string
	LLMTimeout  time.Duration

	EmbedBaseURL string
	EmbedAPIKey  string
	EmbedModel   string
	EmbedDims    int

	EmbedDupThreshold float64
	EmbedRelThreshold float64

	LLMCostInputPerMTok          float64
	LLMCostOutputPerMTok         float64
	DigestUserMonthlyBudgetUSD   float64
	DigestGlobalMonthlyBudgetUSD float64

	LLMPrices               string
	LLMGlobalDailyBudgetUSD float64

	EvalWorkerCount int
	EvalMaxRetries  int
	EvalJobTimeout  time.Duration
	EvalStuckAfter  time.Duration

	WorkerPoolSize          int
	WorkerHeartbeatInterval time.Duration
	WorkerDrainTimeout      time.Duration
	OrphanReaperInterval    time.Duration
	OrphanThreshold         time.Duration

	OpsQueueStaleMinutes    int
	OpsBackupStaleHours     int
	OpsEmailDeadRatePercent int
	OpsEmailDeadMinSample   int

	SchedulerLeaderTTL   time.Duration
	SchedulerLeaderRenew time.Duration

	CalendarReminderLeadMinutes int

	RetentionAuditDays            int
	RetentionAuthEventsDays       int
	RetentionAttemptEventsDays    int
	RetentionXPEventsDays         int
	RetentionLabAIDays            int
	RetentionMCPActionDays        int
	RetentionMCPConnectionDays    int
	RetentionPublicCandidatesDays int

	RetentionAIUsageRawDays   int
	RetentionAIUsageDailyDays int

	TurnstileSiteKey      string
	TurnstileSecretKey    string
	CaptchaBypassSecret   string
	StripeSecretKey       string
	StripePublishableKey  string
	StripeWebhookSecret   string
	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string

	PaymentsDefaultProvider string

	PaymentsCurrency string
}

func Load() *Config {
	cfg := &Config{
		Port:             getEnvDefault("PORT", "8080"),
		Env:              getEnvDefault("ENV", "development"),
		AppVersion:       getEnvDefault("APP_VERSION", "dev"),
		AppCommit:        os.Getenv("APP_COMMIT"),
		AppBuild:         os.Getenv("APP_BUILD"),
		AppBuiltAt:       os.Getenv("APP_BUILT_AT"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		RedisURL:         os.Getenv("REDIS_URL"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		LabTokenSecret:   os.Getenv("LAB_TOKEN_SECRET"),
		CookieSecret:     os.Getenv("COOKIE_SECRET"),
		PresenceIDSecret: os.Getenv("PRESENCE_ID_SECRET"),
		EncryptionKey:    os.Getenv("ENCRYPTION_KEY"),
		DefaultOrgID:     os.Getenv("DEFAULT_ORG_ID"),
		FrontendURL:      getEnvDefault("FRONTEND_URL", "http://localhost:3000"),
		BackendURL:       getEnvDefault("BACKEND_URL", "http://localhost:8080"),

		GoogleMeetClientID:     os.Getenv("GOOGLE_MEET_CLIENT_ID"),
		GoogleMeetClientSecret: os.Getenv("GOOGLE_MEET_CLIENT_SECRET"),
		ZoomClientID:           os.Getenv("ZOOM_CLIENT_ID"),
		ZoomClientSecret:       os.Getenv("ZOOM_CLIENT_SECRET"),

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
		PostHogAPIKey:       os.Getenv("POSTHOG_API_KEY"),
		PostHogHost:         getEnvDefault("POSTHOG_HOST", "https://eu.i.posthog.com"),
		DevEmailAllowlist:   getEnvList("DEV_EMAIL_ALLOWLIST"),
		SignupMode:          getEnvDefault("SIGNUP_MODE", SignupModeOpen),
		SignupAllowedEmails: getEnvList("SIGNUP_ALLOWED_EMAILS"),
		SeedRemoteDevDB:     getEnvBool("DEV_SEED_REMOTE_DB", false),
		CORSExtraOrigins:    getEnvList("CORS_EXTRA_ORIGINS"),
	}

	requireEnum("ENV", cfg.Env, "development", "staging", "production")
	requireEnum("SIGNUP_MODE", cfg.SignupMode, SignupModeOpen, SignupModeClosed)

	requireNonEmpty("DATABASE_URL", cfg.DatabaseURL)
	requireNonEmpty("REDIS_URL", cfg.RedisURL)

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
	cfg.VAPIDPublicKey = os.Getenv("VAPID_PUBLIC_KEY")
	cfg.VAPIDPrivateKey = os.Getenv("VAPID_PRIVATE_KEY")
	cfg.VAPIDSubject = os.Getenv("VAPID_SUBJECT")
	if err := validateVAPID(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject); err != nil {
		slog.Error("invalid web push config", "error", err)
		os.Exit(1)
	}

	if u, err := url.Parse(cfg.FrontendURL); err != nil || u.Hostname() == "" {
		slog.Error("invalid FRONTEND_URL for WebAuthn relying-party config", "value", cfg.FrontendURL)
		os.Exit(1)
	} else {
		cfg.WebAuthnRPID = u.Hostname()
		cfg.WebAuthnRPOrigin = u.Scheme + "://" + u.Host
	}
	cfg.WebAuthnRPDisplayName = getEnvDefault("WEBAUTHN_RP_DISPLAY_NAME", "MindForge")

	cfg.AccessTokenTTL = parseDuration("ACCESS_TOKEN_TTL", "15m")
	cfg.RefreshTokenTTL = parseDuration("REFRESH_TOKEN_TTL", "720h")
	cfg.RefreshReuseGrace = parseDuration("REFRESH_REUSE_GRACE", "30s")
	cfg.EmailVerificationTTL = parseDuration("EMAIL_VERIFICATION_TTL", "24h")
	cfg.PasswordResetTTL = parseDuration("PASSWORD_RESET_TTL", "30m")

	cfg.PasswordBreachCheckEnabled = getEnvBool("PASSWORD_BREACH_CHECK_ENABLED", true)
	cfg.PasswordBreachAPIURL = getEnvDefault("PASSWORD_BREACH_API_URL", "https://api.pwnedpasswords.com/range/")
	cfg.PasswordBreachTimeout = parseDuration("PASSWORD_BREACH_TIMEOUT", "3s")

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
	cfg.LabVerifyParallelPerOrg = getEnvInt("LAB_VERIFY_PARALLEL_PER_ORG", 2)
	cfg.LabBuildValidatePodsMax = getEnvInt("LAB_BUILD_VALIDATE_PODS_MAX", 2)
	cfg.LabBuildDeadline = parseDuration("LAB_BUILD_DEADLINE", "6h")
	cfg.LabsPodUnschedulableGrace = parseDuration("LABS_POD_UNSCHEDULABLE_GRACE", "60s")
	cfg.LabsSessionUnschedulableGrace = parseDuration("LABS_SESSION_UNSCHEDULABLE_GRACE", "0s")

	cfg.TrustedProxyCIDRs = getEnvCIDRs("TRUSTED_PROXY_CIDRS",
		"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16")
	cfg.TrustedClientIPHeader = os.Getenv("TRUSTED_CLIENT_IP_HEADER")
	cfg.LinkedInClientID = os.Getenv("LINKEDIN_CLIENT_ID")
	cfg.LinkedInClientSecret = os.Getenv("LINKEDIN_CLIENT_SECRET")
	cfg.TrustedCountryHeader = strings.TrimSpace(os.Getenv("TRUSTED_COUNTRY_HEADER"))
	switch policy := getEnvDefault("GEO_UNKNOWN_COUNTRY_POLICY", "closed"); policy {
	case "closed":
		cfg.GeoUnknownClosed = true
	case "open":
		cfg.GeoUnknownClosed = false
	default:
		slog.Error("GEO_UNKNOWN_COUNTRY_POLICY must be open or closed", "value", policy)
		os.Exit(1)
	}

	cfg.PistonURL = strings.TrimRight(os.Getenv("PISTON_URL"), "/")
	cfg.PistonTimeout = parseDuration("PISTON_TIMEOUT", "30s")
	cfg.LabSnippetDailyLimit = getEnvInt("LABS_SNIPPET_DAILY_LIMIT", 200)
	cfg.LabsFreePoolMaxConcurrent = getEnvInt("LABS_FREE_POOL_MAX_CONCURRENT", 30)
	cfg.LabsHostMonthlyCostPaise = int64(getEnvInt("LABS_HOST_MONTHLY_COST_PAISE", 0))
	cfg.Judge0URL = strings.TrimRight(os.Getenv("JUDGE0_URL"), "/")
	cfg.Judge0Token = os.Getenv("JUDGE0_TOKEN")
	cfg.Judge0Timeout = parseDuration("JUDGE0_TIMEOUT", "30s")
	cfg.SimilarityThreshold = getEnvFloat("ANTICHEAT_SIMILARITY_THRESHOLD", 0.9)
	if cfg.SimilarityThreshold <= 0 || cfg.SimilarityThreshold > 1 {
		slog.Error("ANTICHEAT_SIMILARITY_THRESHOLD must be in (0, 1]", "value", cfg.SimilarityThreshold)
		os.Exit(1)
	}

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
	cfg.VideoMaxUploadBytes = int64(getEnvInt("VIDEO_MAX_UPLOAD_MB", 2048)) << 20
	if cfg.Env == "production" {
		validateProduction(cfg)
	}

	cfg.LLMProvider = getEnvDefault("LLM_PROVIDER", "disabled")
	cfg.LLMAPIKey = os.Getenv("LLM_API_KEY")
	cfg.LLMBaseURL = os.Getenv("LLM_BASE_URL")
	llmModel, err := resolveLLMModel(cfg.LLMProvider, os.Getenv("LLM_MODEL"), cfg.LLMBaseURL)
	if err != nil {
		slog.Error("config: invalid LLM settings", "error", err)
	}
	cfg.LLMModel = llmModel
	cfg.LLMTimeout = parseDuration("LLM_TIMEOUT", "30s")

	if cfg.LLMProvider != "disabled" && cfg.LLMAPIKey == "" {
		slog.Error("LLM_API_KEY is required when LLM_PROVIDER is not 'disabled'")
		os.Exit(1)
	}

	cfg.EmbedBaseURL = os.Getenv("EMBED_BASE_URL")
	cfg.EmbedAPIKey = os.Getenv("EMBED_API_KEY")
	cfg.EmbedModel = os.Getenv("EMBED_MODEL")
	cfg.EmbedDims = getEnvInt("EMBED_DIMS", 0)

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
	cfg.LLMGlobalDailyBudgetUSD = getEnvFloat("LLM_GLOBAL_DAILY_BUDGET_USD", 0)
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
		cfg.Env, cfg.IsProd(), captchaDisabled, os.Getenv("TURNSTILE_SITE_KEY"), os.Getenv("TURNSTILE_SECRET_KEY"))
	if captchaErr != nil {
		slog.Error(captchaErr.Error())
		os.Exit(1)
	}

	cfg.StripeSecretKey = os.Getenv("STRIPE_SECRET_KEY")
	cfg.StripePublishableKey = os.Getenv("STRIPE_PUBLISHABLE_KEY")
	cfg.StripeWebhookSecret = os.Getenv("STRIPE_WEBHOOK_SECRET")
	cfg.RazorpayKeyID = os.Getenv("RAZORPAY_KEY_ID")
	cfg.RazorpayKeySecret = os.Getenv("RAZORPAY_KEY_SECRET")
	cfg.RazorpayWebhookSecret = os.Getenv("RAZORPAY_WEBHOOK_SECRET")
	cfg.PaymentsDefaultProvider = os.Getenv("PAYMENTS_DEFAULT_PROVIDER")
	cfg.PaymentsCurrency = getEnvDefault("PAYMENTS_CURRENCY", "INR")

	if cfg.StripeSecretKey != "" && cfg.StripeWebhookSecret == "" {
		slog.Error("STRIPE_WEBHOOK_SECRET is required when STRIPE_SECRET_KEY is set")
		os.Exit(1)
	}
	if cfg.RazorpayKeyID != "" && cfg.RazorpayWebhookSecret == "" {
		slog.Error("RAZORPAY_WEBHOOK_SECRET is required when RAZORPAY_KEY_ID is set")
		os.Exit(1)
	}

	if cfg.IsProd() && cfg.SMTPHost == "localhost" {
		slog.Error("SMTP_HOST is required in production (currently unset, defaulting to the local dev relay)")
		os.Exit(1)
	}

	return cfg
}

func (c *Config) PasswordPolicy() pwpolicy.Policy {
	return pwpolicy.Policy{BreachCheck: c.PasswordBreachCheckEnabled, BreachAPI: c.PasswordBreachAPIURL, Timeout: c.PasswordBreachTimeout, UserAgent: "MindForge-Auth"}
}

func (c *Config) Captcha() captcha.Config {
	return captcha.Config{SecretKey: c.TurnstileSecretKey, BypassSecret: c.CaptchaBypassSecret}
}

func (c *Config) Storage() storage.Config {
	return storage.Config{
		Endpoint: c.MinioEndpoint, AccessKey: c.MinioAccessKey, SecretKey: c.MinioSecretKey, UseSSL: c.MinioUseSSL,
		PublicEndpoint: c.MinioPublicEndpoint, PublicUseSSL: c.MinioPublicUseSSL,
		Bucket: c.MinioBucket, PrivateBucket: c.MinioPrivateBucket,
	}
}

func (c *Config) IsProd() bool {
	return c.Env != "development"
}

func (c *Config) IsLocalDev() bool {
	return c.Env == "development"
}

var localDBHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true, "postgres": true}

const (
	SignupModeOpen   = "open"
	SignupModeClosed = "closed"
)

func (c *Config) SignupAllowlisted(email string) bool {
	for _, allowed := range c.SignupAllowedEmails {
		if strings.EqualFold(allowed, email) {
			return true
		}
	}
	return false
}

func (c *Config) ShouldSeedDev() bool {
	return !c.IsProd() && (c.IsLocalDB() || c.SeedRemoteDevDB)
}

func (c *Config) IsLocalDB() bool {
	u, err := url.Parse(c.DatabaseURL)
	return err == nil && localDBHosts[u.Hostname()]
}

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

func (c *Config) EmailFromHeader() string {
	return (&mail.Address{Name: c.EmailFromName, Address: c.EmailFrom}).String()
}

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

func (c *Config) PushEnabled() bool { return c.VAPIDPublicKey != "" }

func validateVAPID(public, private, subject string) error {
	if public == "" && private == "" && subject == "" {
		return nil
	}
	if public == "" || private == "" || subject == "" {
		return errors.New("VAPID_PUBLIC_KEY, VAPID_PRIVATE_KEY and VAPID_SUBJECT must be set together")
	}
	if b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(public, "=")); err != nil || len(b) != 65 {
		return errors.New("VAPID_PUBLIC_KEY must be an unpadded base64url P-256 public key (65 bytes)")
	}
	if b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(private, "=")); err != nil || len(b) != 32 {
		return errors.New("VAPID_PRIVATE_KEY must be an unpadded base64url P-256 private key (32 bytes)")
	}
	if !strings.HasPrefix(subject, "mailto:") && !strings.HasPrefix(subject, "https://") {
		return errors.New("VAPID_SUBJECT must start with mailto: or https://")
	}
	return nil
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

func getEnvImageProfiles(key string) map[string]string {
	out, err := ParseImageProfiles(os.Getenv(key))
	if err != nil {
		slog.Error("invalid env var", "key", key, "error", err)
		os.Exit(1)
	}
	return out
}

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
