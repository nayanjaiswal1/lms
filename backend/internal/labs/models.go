package labs

import (
	"encoding/json"
	"time"

	"github.com/mindforge/backend/internal/lablimits"
)

const (
	MaxConcurrentSessionsDefault = 20
	MaxSessionDurationDefault    = 120
	MaxSessionDurationCap        = lablimits.MaxSessionDurationCap
	MaxHintsPerTask              = 3
	VerifyRateLimitSeconds       = 3

	DefaultVerifyTimeoutSeconds = 10
	MaxVerifyTimeoutSeconds     = 120

	verifyExecGraceSeconds = 5

	HintRateLimitSeconds = 3

	AICircuitFailureThreshold = 3
	AICircuitFailureWindow    = 60 * time.Second
	AICircuitOpenDuration     = 2 * time.Minute

	ProvisionTimeoutSeconds = 180

	ProvisionReapGraceSeconds = 60

	ProvisionFailureCircuitBreakerThreshold = 3
	ProvisionFailureCircuitBreakerWindow    = 10 * time.Minute

	IdleTimeoutMinutes = 15

	IdleReapMinutes = 30

	FreeTierID = "individual_free"

	FreePoolRetryAfterSeconds = 60

	AbuseCPUShare    = 0.9
	AbuseStrikeLimit = 5
	AbuseIdleMinutes = 3

	MaxExecOutputBytes = 256 * 1024

	MaxWriteFileBytes = 2 * 1024 * 1024
	ContainerCPU      = "1.0"
	ContainerMemoryMB = 512
	ContainerDiskGB   = 3

	DefaultContainerPidsLimit = 512
	NestedContainerPidsLimit  = 2048

	ContainerNofileLimit = 65536

	SharedLabNetwork    = "mindforge-labs"
	SessionNetworkLabel = "mindforge.lab-session=1"

	NestedContainerCPU      = "2.0"
	NestedContainerMemoryMB = 1536

	NestedContainerDiskGB = 10

	NestedLabNetwork = "mindforge-labs-dind"

	WarmContainerNamePrefix = "mindforge-warm-"

	ValidationContainerNamePrefix = "mindforge-validate-"

	ProbeContainerNamePrefix = "mindforge-probe-"

	SetupScriptTimeoutSeconds = 120

	CPUBurstContainerCPU = "2.0"

	DebugIDEContainerCPU      = "2.0"
	DebugIDEContainerMemoryMB = 2048

	DebugIDEContainerDiskGB = 5

	DebugGradeTimeoutSeconds = 90

	DebugGradeCooldownSeconds = 30

	MaxWriteupReviewsPerSession = 3
)

const (
	WarmPoolModeAuto  = "auto"
	WarmPoolModeFixed = "fixed"
	WarmPoolModeOff   = "off"

	WarmPoolDefaultMaxSize = 5

	WarmPoolDefaultWarmupSeconds = 20.0

	WarmPoolSafetyFactor = 2.0

	WarmPoolMinExpectedArrivals = 0.1

	WarmPoolMaxOverrideSize = 20

	WarmupEWMAAlpha = 0.2
)

const (
	ScopeModule     = "module"
	ScopeCourse     = "course"
	ScopeStandalone = "standalone"

	LabTypeTerminal   = "terminal"
	LabTypeCode       = "code"
	LabTypePlayground = "playground"
	LabTypeGuided     = "guided"
	LabTypeSandbox    = "sandbox"
	LabTypeDebug      = "debug"

	GraderScript        = "script"
	GraderWriteupReview = "writeup_review"

	DebugStackDjango    = "django"
	DebugStackFastAPI   = "fastapi"
	DebugStackReact     = "react"
	DebugStackFullstack = "fullstack"

	DebugCategoryMigrations    = "migrations"
	DebugCategoryDataModel     = "data-model"
	DebugCategoryPerformance   = "performance"
	DebugCategoryConcurrency   = "concurrency"
	DebugCategoryServiceComm   = "service-comm"
	DebugCategoryConfig        = "config"
	DebugCategorySecurity      = "security"
	DebugCategoryErrors        = "errors"
	DebugCategoryReactHooks    = "react-hooks"
	DebugCategoryReactRaces    = "react-races"
	DebugCategoryReactState    = "react-state"
	DebugCategoryReactPerf     = "react-perf"
	DebugCategoryReactSSR      = "react-ssr"
	DebugCategoryReactContract = "react-contract"
	DebugCategoryCrossStack    = "cross-stack"

	DebugDifficultyBeginner     = "beginner"
	DebugDifficultyIntermediate = "intermediate"
	DebugDifficultyAdvanced     = "advanced"
	DebugDifficultyExpert       = "expert"

	LabBuildStatusQueued    = "queued"
	LabBuildStatusRendering = "rendering"
	LabBuildStatusVerifying = "verifying"
	LabBuildStatusVerified  = "verified"
	LabBuildStatusFailed    = "failed"

	LabLayoutSplit   = "split"
	LabLayoutConsole = "console"

	LibraryVisibilityPrivate  = "private"
	LibraryVisibilityOrg      = "org"
	LibraryVisibilityPlatform = "platform"

	SessionStatusProvisioning    = "provisioning"
	SessionStatusRunning         = "running"
	SessionStatusPaused          = "paused"
	SessionStatusCompleted       = "completed"
	SessionStatusExpired         = "expired"
	SessionStatusFailed          = "failed"
	SessionStatusTerminatedAbuse = "terminated_abuse"
)

func isNonTerminalStatus(status string) bool {
	switch status {
	case SessionStatusProvisioning, SessionStatusRunning, SessionStatusPaused:
		return true
	default:
		return false
	}
}

const (
	EndReasonTimeLimit        = "time_limit"
	EndReasonIdleTimeout      = "idle_timeout"
	EndReasonProvisionTimeout = "provision_timeout"
	EndReasonProvisionFailed  = "provision_failed"

	EndReasonNoCapacity = "no_capacity"

	NoCapacityMessage = "No lab capacity right now: other labs are using all the available CPU. Please try again in a minute."

	LabFilesMissingMessage = "This lab can't start because its files are missing. Please try another lab for now."

	ProvisionFailedMessage = "The lab environment could not be provisioned. This is usually a temporary infrastructure issue. Please try again."

	EndReasonResetFailed = "reset_failed"

	EndReasonCPUAbuse = "cpu_abuse"

	EndReasonUserEnded = "user_ended"

	TaskStatusPending = "pending"
	TaskStatusPassed  = "passed"
	TaskStatusSkipped = "skipped"

	InteractionTypeHint          = "hint"
	InteractionTypeExplain       = "explain"
	InteractionTypeDiagnose      = "diagnose"
	InteractionTypeGenerate      = "generate"
	InteractionTypeWriteupReview = "writeup_review"

	ProtocolHTTP  = "http"
	ProtocolHTTPS = "https"
	ProtocolTCP   = "tcp"

	UsageEventContainerSeconds  = "container_seconds"
	UsageEventAITokens          = "ai_tokens"
	UsageEventValidationSeconds = "validation_seconds"

	RepoCloneStatusPending = "pending"
	RepoCloneStatusCloned  = "cloned"
	RepoCloneStatusFailed  = "failed"
	RepoCloneStatusSkipped = "skipped"
)

type TaskSnapshot struct {
	ID                 string `json:"id"`
	Position           int    `json:"position"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	VerificationScript string `json:"verification_script"`
	HintContext        string `json:"hint_context,omitempty"`
	ExplanationContext string `json:"explanation_context,omitempty"`
	Points             int    `json:"points"`
	IsOptional         bool   `json:"is_optional"`
	IsStateful         bool   `json:"is_stateful"`

	VerifyTimeoutSeconds int `json:"verify_timeout_seconds,omitempty"`

	Grader string `json:"grader"`
}

type LabOrgConfig struct {
	OrgID string `json:"org_id"`

	DebugUI               string    `json:"debug_ui"`
	MaxConcurrentSessions int       `json:"max_concurrent_sessions"`
	MaxSessionDuration    int       `json:"max_session_duration"`
	AllowedImages         []string  `json:"allowed_images"`
	EgressProxyEnabled    bool      `json:"egress_proxy_enabled"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type LabDefinition struct {
	ID          string  `json:"id"`
	OrgID       string  `json:"org_id"`
	CourseID    *string `json:"course_id"`
	ModuleID    *string `json:"module_id"`
	Scope       string  `json:"scope"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	LabType     string  `json:"lab_type"`
	Environment string  `json:"environment"`

	PreviewPort int `json:"preview_port"`

	Language    *string `json:"language"`
	SetupScript *string `json:"setup_script"`

	RunScript          *string `json:"-"`
	MaxDuration        int     `json:"max_duration"`
	MaxResets          int     `json:"max_resets"`
	HintPenaltyPct     int     `json:"hint_penalty_pct"`
	IsRequired         bool    `json:"is_required"`
	IsPublished        bool    `json:"is_published"`
	PublishedVersionID *string `json:"published_version_id"`

	WorkspaceLayout string    `json:"workspace_layout"`
	CreatedBy       string    `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	LibraryVisibility string `json:"library_visibility"`

	BuildID *string `json:"build_id,omitempty"`
}

type LabTask struct {
	ID                   string    `json:"id"`
	LabID                string    `json:"lab_id"`
	Position             int       `json:"position"`
	Title                string    `json:"title"`
	Description          string    `json:"description"`
	VerificationScript   string    `json:"verification_script"`
	HintContext          *string   `json:"hint_context"`
	ExplanationContext   *string   `json:"explanation_context"`
	Points               int       `json:"points"`
	IsOptional           bool      `json:"is_optional"`
	IsStateful           bool      `json:"is_stateful"`
	VerifyTimeoutSeconds *int      `json:"verify_timeout_seconds"`
	CreatedAt            time.Time `json:"created_at"`
}

type LabTaskVersion struct {
	ID          string          `json:"id"`
	LabID       string          `json:"lab_id"`
	Version     int             `json:"version"`
	Tasks       json.RawMessage `json:"tasks"`
	PublishedBy string          `json:"published_by"`
	PublishedAt time.Time       `json:"published_at"`
}

type LabSession struct {
	ID            string    `json:"id"`
	LabID         string    `json:"lab_id"`
	TaskVersionID string    `json:"task_version_id"`
	UserID        string    `json:"user_id"`
	OrgID         string    `json:"org_id"`
	ContainerID   *string   `json:"container_id"`
	ContainerHost *string   `json:"container_host"`
	Status        string    `json:"status"`
	ResetCount    int       `json:"reset_count"`
	Score         int       `json:"score"`
	IsTest        bool      `json:"is_test"`
	StartedAt     time.Time `json:"started_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	PausedSeconds int       `json:"paused_seconds"`

	PausedAt     *time.Time `json:"paused_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at"`
	LastActiveAt time.Time  `json:"last_active_at"`

	EndReason *string `json:"end_reason"`

	ProvisionError *string `json:"provision_error,omitempty"`

	ModuleID *string `json:"module_id,omitempty"`

	VariantKey *string `json:"variant_key,omitempty"`

	RequiredPassedAt *time.Time `json:"required_passed_at,omitempty"`

	MissionStartedAt *time.Time `json:"mission_started_at"`
}

const maxCatalogSearch = 100

type CatalogFilter struct {
	Kind       string
	Stack      string
	Category   string
	Difficulty string
	Search     string
}

type LabCatalogEntry struct {
	LabID       string   `json:"lab_id"`
	Title       string   `json:"title"`
	LabType     string   `json:"lab_type"`
	Stack       string   `json:"stack"`
	Category    string   `json:"category"`
	Difficulty  string   `json:"difficulty"`
	Skills      []string `json:"skills"`
	MaxDuration int      `json:"max_duration"`

	Status string `json:"status"`

	BestScore *int `json:"best_score"`
}

type ActiveLabSession struct {
	SessionID    string    `json:"session_id"`
	LabID        string    `json:"lab_id"`
	LabTitle     string    `json:"lab_title"`
	LabType      string    `json:"lab_type"`
	Status       string    `json:"status"`
	StartedAt    time.Time `json:"started_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	LastActiveAt time.Time `json:"last_active_at"`
}

type LabTaskCompletion struct {
	ID          string     `json:"id"`
	SessionID   string     `json:"session_id"`
	TaskID      string     `json:"task_id"`
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	HintsUsed   int        `json:"hints_used"`
	CompletedAt *time.Time `json:"completed_at"`
}

type LabAIInteraction struct {
	ID              string    `json:"id"`
	SessionID       string    `json:"session_id"`
	TaskID          *string   `json:"task_id"`
	InteractionType string    `json:"interaction_type"`
	HintLevel       *int      `json:"hint_level"`
	CacheKey        *string   `json:"cache_key"`
	Prompt          string    `json:"prompt"`
	Response        string    `json:"response"`
	TokensUsed      *int      `json:"tokens_used"`
	CreatedAt       time.Time `json:"created_at"`
}

type LabEgressRule struct {
	ID        string    `json:"id"`
	LabID     string    `json:"lab_id"`
	Host      string    `json:"host"`
	Port      *int      `json:"port"`
	Protocol  string    `json:"protocol"`
	Reason    *string   `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type LabUsageEvent struct {
	ID         int64     `json:"id"`
	OrgID      string    `json:"org_id"`
	SessionID  *string   `json:"session_id"`
	EventType  string    `json:"event_type"`
	Quantity   int64     `json:"quantity"`
	Image      *string   `json:"image"`
	RecordedAt time.Time `json:"recorded_at"`
}

type LabAnalytics struct {
	LabID             string          `json:"lab_id"`
	Day               time.Time       `json:"day"`
	SessionsStarted   int             `json:"sessions_started"`
	SessionsCompleted int             `json:"sessions_completed"`
	AvgDurationSec    int             `json:"avg_duration_sec"`
	AvgScore          float64         `json:"avg_score"`
	TotalHintsUsed    int             `json:"total_hints_used"`
	PerTaskPassRate   json.RawMessage `json:"per_task_pass_rate"`
	ComputedAt        time.Time       `json:"computed_at"`
}

func (t *TaskSnapshot) VerifyTimeout() int {
	switch {
	case t.VerifyTimeoutSeconds <= 0:
		return DefaultVerifyTimeoutSeconds
	case t.VerifyTimeoutSeconds > MaxVerifyTimeoutSeconds:
		return MaxVerifyTimeoutSeconds
	}
	return t.VerifyTimeoutSeconds
}
