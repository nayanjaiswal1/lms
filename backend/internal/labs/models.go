package labs

import (
	"encoding/json"
	"time"
)

// ─── Platform constants ───────────────────────────────────────────────────────

const (
	MaxConcurrentSessionsDefault = 20
	MaxSessionDurationDefault    = 120 // minutes
	MaxHintsPerTask              = 3
	VerifyRateLimitSeconds       = 3
	// DefaultVerifyTimeoutSeconds is the verification exec cap when a task
	// sets no verify_timeout_seconds; MaxVerifyTimeoutSeconds is the ceiling
	// for a task that does (a verifier that pushes and waits for CI).
	DefaultVerifyTimeoutSeconds = 10
	MaxVerifyTimeoutSeconds     = 120
	// verifyExecGraceSeconds is added to the exec cap for the context
	// backstop deadline.
	verifyExecGraceSeconds = 5
	// HintRateLimitSeconds bounds how often a single (session, task) can
	// request a hint — same SetNX-based collapse VerifyRateLimitSeconds
	// uses, so a double-click can't burn two hint levels (or two AI calls)
	// for one intended request.
	HintRateLimitSeconds = 3
	// AICircuitFailureThreshold/Window/OpenDuration implement the shared
	// Redis-backed AI circuit breaker (docs/labs.md "Runaway AI retry
	// storms"): after this many consecutive AI failures within Window, the
	// breaker opens for OpenDuration and every AI endpoint across every API
	// replica returns ErrAICircuitOpen instead of calling the provider.
	AICircuitFailureThreshold = 3
	AICircuitFailureWindow    = 60 * time.Second
	AICircuitOpenDuration     = 2 * time.Minute
	// ProvisionTimeoutSeconds must cover docker run + the setup_script's
	// readiness probe across DockerContainerService.Start's retry loop.
	// Web-app lab images (lab-python-web, lab-node-web) boot a dev server
	// via their entrypoint's app-runner before the probe passes — Vite cold
	// starts alone can take >15s under the 1-CPU/512MB container limits, so
	// the old 30s budget hard-failed sessions that were about to succeed.
	// Nested-Docker images additionally need room for startNamed's full
	// scoped-then-privileged retry on a proxied-socket host: the scoped
	// attempt runs its entrypoint's own ~70s dockerd-readiness loop to
	// completion before failing, then the privileged retry needs another
	// ~20-30s to boot dockerd for real — comfortably under this budget with
	// margin. A real Linux Docker Engine host never hits the retry at all,
	// so this larger ceiling costs it nothing.
	ProvisionTimeoutSeconds = 180
	// ProvisionReapGraceSeconds is added on top of ProvisionTimeoutSeconds
	// before lab.expire_sessions reaps a 'provisioning' row — the in-process
	// goroutine's own context timeout is the normal path (it marks the
	// session 'failed' itself well before this fires); this is only a
	// backstop for when that goroutine never got to run at all (e.g. the
	// backend restarted mid-provision), so it must stay comfortably above
	// ProvisionTimeoutSeconds to never race the normal path.
	ProvisionReapGraceSeconds = 60
	// ProvisionFailureCircuitBreakerThreshold/Window: if a lab fails to
	// provision this many times within this window (across all users),
	// StartSession stops accepting new sessions for it — see
	// ErrLabProvisioningUnstable. Protects the Docker host from a broken
	// image/setup_script getting hammered by every student's retry.
	ProvisionFailureCircuitBreakerThreshold = 3
	ProvisionFailureCircuitBreakerWindow    = 10 * time.Minute
	// IdleTimeoutMinutes is how long a session may go without any activity
	// (terminal keystroke, verify, file edit, run/submit, ws-token mint —
	// every one of those bumps last_active_at) before lab.expire_sessions
	// PAUSES its container. Pausing stops CPU billing without destroying the
	// student's work; the session is resumed on the next ws-token mint.
	IdleTimeoutMinutes = 15
	// IdleReapMinutes is how long a session may stay paused-and-untouched
	// before it is genuinely closed out and its container destroyed. A paused
	// container still holds its memory and disk, so it cannot be held forever
	// — but the student gets a wide window to come back to it, which the old
	// "kill at 15 minutes" behavior did not give them. expires_at still caps
	// the whole thing regardless.
	IdleReapMinutes = 30
	// FreeTierID is the pricing tier whose running hosted sessions count
	// against the free-pool cap (LABS_FREE_POOL_MAX_CONCURRENT).
	FreeTierID = "individual_free"
	// FreePoolRetryAfterSeconds is the Retry-After sent when the free pool is full.
	FreePoolRetryAfterSeconds = 60
	// AbuseCPUShare / AbuseStrikeLimit / AbuseIdleMinutes: a container using
	// at least AbuseCPUShare of its profile's CPU allotment (see
	// ImageProfile.AbuseCPUPercent) for AbuseStrikeLimit consecutive
	// one-minute ticks, with no student activity for AbuseIdleMinutes, is
	// killed as a miner/runaway.
	AbuseCPUShare    = 0.9
	AbuseStrikeLimit = 5
	AbuseIdleMinutes = 3
	// MaxExecOutputBytes caps how much stdout (and, separately, stderr) is
	// captured from a single sandbox exec. Without a cap, a student can point
	// any exec-backed endpoint (file read, resources, verify, run) at a
	// multi-gigabyte file they created in their own container and force the
	// API process to buffer all of it in memory. Output past the cap is
	// discarded and the payload is marked truncated.
	MaxExecOutputBytes = 256 * 1024
	// MaxWriteFileBytes bounds a single lab file write. The workdir is a
	// 3 GB container disk; the API has no business relaying anything close to
	// that through a JSON request body.
	MaxWriteFileBytes = 2 * 1024 * 1024
	ContainerCPU      = "1.0"
	ContainerMemoryMB = 512
	ContainerDiskGB   = 3
	// DefaultContainerPidsLimit caps processes per standard lab container
	// (fork-bomb guard, audit H-12); LABS_PIDS_LIMIT overrides it.
	// NestedContainerPidsLimit is higher: a nested dockerd plus its own
	// containers legitimately runs many processes.
	DefaultContainerPidsLimit = 512
	NestedContainerPidsLimit  = 2048
	// ContainerNofileLimit is the soft=hard open-file ulimit per container.
	ContainerNofileLimit = 65536
	// SharedLabNetwork is the legacy shared bridge used when per-session
	// networks are off. SessionNetworkLabel tags per-session networks so an
	// operator can prune strays: docker network prune --filter label=...
	SharedLabNetwork    = "mindforge-labs"
	SessionNetworkLabel = "mindforge.lab-session=1"
	// NestedContainerCPU/NestedContainerMemoryMB size the "nested-docker"
	// ImageProfile (see profile.go) — a nested dockerd plus a student
	// `docker build` cannot fit in the default 1 CPU / 512MB; without this
	// override those sessions OOM silently under any real load even though
	// they work fine on an otherwise-idle dev machine.
	NestedContainerCPU      = "2.0"
	NestedContainerMemoryMB = 1536
	// NestedContainerDiskGB bounds the nested dockerd's own storage (image
	// layers, a student's `docker build` output) on the Kubernetes runtime,
	// where it's an emptyDir sharing the node's disk — see
	// KubernetesContainerService.startPod. Unbounded, one nested-docker
	// session's image pulls/builds could fill the node and evict every other
	// pod on it, including other students' sessions. The Docker runtime
	// enforces the same number via --storage-opt (ImageProfile.DiskGB).
	NestedContainerDiskGB = 10
	// NestedLabNetwork isolates nested-Docker (elevated, SYS_ADMIN-holding)
	// containers onto their own bridge, separate from the shared
	// "mindforge-labs" network every ordinary (--cap-drop ALL, no added
	// capabilities) lab container runs on — see docs/labs.md "Nested Docker
	// labs" for why L2 adjacency to unelevated containers is the risk this
	// avoids. Must exist (docker-compose.*.yml creates it) and must also be
	// attached to the labproxy service so the terminal proxy can still reach
	// these containers' ttyd port. Used as the "nested-docker" ImageProfile's
	// Network field (see profile.go / main.go's profile catalog).
	NestedLabNetwork = "mindforge-labs-dind"
	// WarmContainerNamePrefix names pre-provisioned pool sandboxes
	// ("mindforge-warm-{warmID}"), keeping them out of LabCleanupHandler's
	// "mindforge-lab-" orphan scan — the warm-pool reconciler owns their
	// lifecycle instead.
	WarmContainerNamePrefix = "mindforge-warm-"
	// ValidationContainerNamePrefix names clean-room grader / build-verify
	// sandboxes; LabCleanupHandler already sweeps this prefix.
	ValidationContainerNamePrefix = "mindforge-validate-"
	// ProbeContainerNamePrefix names the throwaway container the lab agent
	// creates once at startup to verify --storage-opt support.
	ProbeContainerNamePrefix = "mindforge-probe-"
	// SetupScriptTimeoutSeconds bounds a lab's setup_script. It runs at CLAIM
	// time now (Service.prepareLabEnvironment), so it is on the student's
	// critical path — a lab whose setup genuinely needs minutes is a lab
	// authoring problem, not something to widen this for.
	SetupScriptTimeoutSeconds = 120
	// DebugIDEContainerCPU/MemoryMB size the "debug-ide" ImageProfile
	// (docs/debug-labs.md §2: 2 CPU / 2048 MB / 5 GB, not elevated).
	DebugIDEContainerCPU      = "2.0"
	DebugIDEContainerMemoryMB = 2048
	// DebugIDEContainerDiskGB is the profile's disk allowance, enforced on
	// Docker via --storage-opt when LABS_STORAGE_QUOTA_ENABLED is on.
	DebugIDEContainerDiskGB = 5
	// DebugGradeTimeoutSeconds bounds one grade.sh invocation
	// (docs/debug-labs.md §4: symptom/regression/student-test restart the
	// app, build a fresh grade_<seed> DB, and run the probe/test matrix —
	// wider than VerifyTask's terminal/guided timeout for exactly that
	// reason).
	DebugGradeTimeoutSeconds = 90
	// DebugGradeCooldownSeconds rate-limits grade.sh invocations per session
	// (docs/debug-labs.md §4's abuse-defense table: "Spam Check" ->
	// "Cooldown + existing attempts counter"). Wider than the generic
	// VerifyRateLimitSeconds because a grade.sh run is far more expensive
	// (fresh DB + full test/probe matrix vs. one exec).
	DebugGradeCooldownSeconds = 30
	// MaxWriteupReviewsPerSession caps AI-graded written-reflection
	// submissions (docs/debug-labs.md §6: "≤ 3 per session").
	MaxWriteupReviewsPerSession = 3
)

// ─── Warm pool sizing ────────────────────────────────────────────────────────
//
// The pool is sized per IMAGE from Little's Law — see computeWarmTarget in
// warmpool.go for the derivation and for what this replaced.

const (
	// Warm pool modes (WarmPoolOverride.Mode / lab_warm_pool_decisions.mode).
	WarmPoolModeAuto  = "auto"
	WarmPoolModeFixed = "fixed"
	WarmPoolModeOff   = "off"

	// WarmPoolDefaultMaxSize ceilings any single image's pool when the operator
	// has set no LABS_WARM_POOL_OVERRIDES size for it. A backstop against a
	// runaway demand signal, not a tuning knob.
	WarmPoolDefaultMaxSize = 5

	// WarmPoolDefaultWarmupSeconds is the assumed warm-start latency for an
	// image the pool has never successfully started. Deliberately pessimistic:
	// over-estimating costs one extra idle container, under-estimating hands a
	// student the cold start the pool exists to prevent. Replaced by the
	// measured EWMA (lab_image_warmup_stats) after the first sample.
	WarmPoolDefaultWarmupSeconds = 20.0

	// WarmPoolSafetyFactor multiplies the Little's Law target to absorb arrival
	// burstiness — real lab starts are not Poisson-smooth, a class clicks
	// together. 2 means "hold twice the average-case need".
	WarmPoolSafetyFactor = 2.0

	// WarmPoolMinExpectedArrivals is the floor below which warming is not worth
	// the RAM: if fewer than this many students are expected to ask for an
	// image during one of its own warmup windows, the pool holds nothing. This
	// is what makes a fast image (short W) correctly pool nothing under light
	// traffic while a slow image at the same traffic still pools — the
	// distinction the old lab-keyed, W-less formula could not express.
	WarmPoolMinExpectedArrivals = 0.1

	// WarmPoolMaxOverrideSize bounds any single LABS_WARM_POOL_OVERRIDES size,
	// so a mistyped extra zero cannot ask the reconciler to hold 200
	// containers of one image. The global cap would eventually stop it, but
	// only after starving every other image's pool first.
	WarmPoolMaxOverrideSize = 20

	// WarmupEWMAAlpha weights the newest warm-start measurement in the
	// per-image moving average. 0.2 tracks a permanent change in start cost
	// within ~20 samples without letting one slow start move the target.
	WarmupEWMAAlpha = 0.2
)

// ─── Enumerations (mirror the DB CHECK constraints) ──────────────────────────

const (
	// Lab scopes
	ScopeModule     = "module"
	ScopeCourse     = "course"
	ScopeStandalone = "standalone"

	// Lab types
	LabTypeTerminal   = "terminal"
	LabTypeCode       = "code"
	LabTypePlayground = "playground"
	LabTypeGuided     = "guided"
	LabTypeSandbox    = "sandbox"
	LabTypeDebug      = "debug"

	// Task graders (mirrors lab_tasks_grader_check / lab_task_version_items_
	// grader_check — migration 045). 'script' dispatches through the ordinary
	// verification_script exec path; 'writeup_review' tasks are only ever
	// completed via POST .../writeup-review, never VerifyTask/SubmitAll. See
	// backend/internal/labkinds for which lab kinds use which grader.
	GraderScript        = "script"
	GraderWriteupReview = "writeup_review"

	// Debug lab-kind stacks — Go-side convention only (not a DB CHECK; see
	// migration 045's header comment), mirrored by labkinds.DebugKind.
	DebugStackDjango    = "django"
	DebugStackFastAPI   = "fastapi"
	DebugStackReact     = "react"
	DebugStackFullstack = "fullstack"

	// Debug lab-kind categories — Go-side convention only (open-ended, not a
	// DB CHECK).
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

	// Catalog difficulties (mirrors lab_catalog_meta_difficulty_check — a
	// closed, platform-wide 4-level rubric shared by courses/paths/labs).
	DebugDifficultyBeginner     = "beginner"
	DebugDifficultyIntermediate = "intermediate"
	DebugDifficultyAdvanced     = "advanced"
	DebugDifficultyExpert       = "expert"

	// Scenario build statuses (mirrors lab_builds_status_check — generic
	// build lifecycle, the same for every lab kind).
	LabBuildStatusQueued    = "queued"
	LabBuildStatusRendering = "rendering"
	LabBuildStatusVerifying = "verifying"
	LabBuildStatusVerified  = "verified"
	LabBuildStatusFailed    = "failed"

	// Workspace layouts
	LabLayoutSplit   = "split"
	LabLayoutConsole = "console"

	// Library visibility (course_modules.lab_id placement eligibility)
	LibraryVisibilityPrivate  = "private"
	LibraryVisibilityOrg      = "org"
	LibraryVisibilityPlatform = "platform"

	// Session statuses
	SessionStatusProvisioning    = "provisioning"
	SessionStatusRunning         = "running"
	SessionStatusPaused          = "paused"
	SessionStatusCompleted       = "completed"
	SessionStatusExpired         = "expired"
	SessionStatusFailed          = "failed"
	SessionStatusTerminatedAbuse = "terminated_abuse"
)

// isNonTerminalStatus reports whether a session status is still "alive" —
// provisioning, running, or paused. Used wherever code must decide if a
// session row is still worth acting on (idempotency-key resolution, resume
// paths) rather than duplicating the four terminal statuses at each call
// site.
func isNonTerminalStatus(status string) bool {
	switch status {
	case SessionStatusProvisioning, SessionStatusRunning, SessionStatusPaused:
		return true
	default:
		return false
	}
}

const (
	// End reasons — mirrors the lab_sessions_end_reason_check CHECK
	// constraint. time_limit/idle_timeout come from lab.expire_sessions
	// reaping a running/paused session; provision_timeout is the same job
	// reaping a session stuck in 'provisioning' past ProvisionReapGraceSeconds;
	// provision_failed is provisionContainer's own immediate-failure path
	// (container.Start returned an error before the timeout ever mattered).
	EndReasonTimeLimit        = "time_limit"
	EndReasonIdleTimeout      = "idle_timeout"
	EndReasonProvisionTimeout = "provision_timeout"
	EndReasonProvisionFailed  = "provision_failed"
	// EndReasonNoCapacity marks a session whose sandbox could not be scheduled because the cluster
	// had no free CPU; the student is told to retry (NoCapacityMessage).
	EndReasonNoCapacity = "no_capacity"
	// NoCapacityMessage is what a student sees when their lab could not be scheduled.
	NoCapacityMessage = "No lab capacity right now: other labs are using all the available CPU. Please try again in a minute."
	// EndReasonResetFailed marks a session terminated because its staged
	// reset could not bring up a replacement container. The old container is
	// already gone at that point, so leaving the session "running" would hand
	// the student a terminal wired to nothing.
	EndReasonResetFailed = "reset_failed"
	// EndReasonCPUAbuse marks a session killed by lab.monitor_resources for
	// sustained unattended high CPU; its status is SessionStatusTerminatedAbuse.
	EndReasonCPUAbuse = "cpu_abuse"

	// Task completion statuses
	TaskStatusPending = "pending"
	TaskStatusPassed  = "passed"
	TaskStatusSkipped = "skipped"

	// AI interaction types
	InteractionTypeHint          = "hint"
	InteractionTypeExplain       = "explain"
	InteractionTypeDiagnose      = "diagnose"
	InteractionTypeGenerate      = "generate"
	InteractionTypeWriteupReview = "writeup_review"

	// Egress rule protocols
	ProtocolHTTP  = "http"
	ProtocolHTTPS = "https"
	ProtocolTCP   = "tcp"

	// Usage event types
	UsageEventContainerSeconds  = "container_seconds"
	UsageEventAITokens          = "ai_tokens"
	UsageEventValidationSeconds = "validation_seconds"

	// Repo-clone statuses (Batch 3 lab-container auto-clone hook — see
	// Service.runRepoClone). RepoCloneStatusPending exists in migration 023's
	// check constraint but is unused here: the clone runs synchronously
	// inside provisionContainer, so a session only ever lands directly on
	// cloned/failed/skipped.
	RepoCloneStatusPending = "pending"
	RepoCloneStatusCloned  = "cloned"
	RepoCloneStatusFailed  = "failed"
	RepoCloneStatusSkipped = "skipped"
)

// ─── JSONB payload types ──────────────────────────────────────────────────────

// TaskSnapshot is the shape of a single task record stored inside the
// lab_task_versions.tasks JSONB array. It freezes the task content at publish
// time so future edits to lab_tasks do not alter historical sessions.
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
	// VerifyTimeoutSeconds is 0 for the default; see VerifyTimeout.
	VerifyTimeoutSeconds int `json:"verify_timeout_seconds,omitempty"`
	// Grader is GraderScript (default) or GraderWriteupReview — see those
	// constants' doc comments. Only meaningful for a lab-kind-backed lab
	// (docs/debug-labs.md); every hand-authored lab type's tasks are always
	// 'script'.
	Grader string `json:"grader"`
}

// ─── Domain rows ─────────────────────────────────────────────────────────────

type LabOrgConfig struct {
	OrgID string `json:"org_id"`
	// DebugUI is org_settings.labs.debug_ui: which workspace composed (debug)
	// labs render — DebugUIOld (side-panel, the default) or DebugUINew
	// (mission briefing + Start gate + activity tracking).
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
	// PreviewPort is the container port where the lab's own application
	// listens (Django/FastAPI/Vite web labs); 0 = no live preview pane.
	// Served to the browser through labproxy's /preview/{token}/ proxy.
	PreviewPort int `json:"preview_port"`
	// Language is the authoritative language for a "code" type lab (required
	// by the DB CHECK constraint whenever lab_type = 'code'; nil for
	// terminal/guided/playground labs, which have no student code editor).
	Language    *string `json:"language"`
	SetupScript *string `json:"setup_script"`
	// RunScript is the instructor-authored sample-test command for sandbox
	// labs, executed in the session container by POST /sessions/:id/run.
	// nil = no Run button. Never serialized to students (see labStudentResponse
	// — only a has_run_script boolean crosses the wire).
	RunScript          *string `json:"-"`
	MaxDuration        int     `json:"max_duration"`
	MaxResets          int     `json:"max_resets"`
	HintPenaltyPct     int     `json:"hint_penalty_pct"`
	IsRequired         bool    `json:"is_required"`
	IsPublished        bool    `json:"is_published"`
	PublishedVersionID *string `json:"published_version_id"`
	// WorkspaceLayout selects how the student workspace is arranged: "split"
	// (default, side-by-side task list + terminal/editor) or "console"
	// (Google Cloud Shell style — full-width checklist with a collapsible
	// terminal drawer). See migration 033_lab_workspace_layout.sql.
	WorkspaceLayout string    `json:"workspace_layout"`
	CreatedBy       string    `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	// LibraryVisibility gates cross-org placement via "Add from library":
	// "private" (this org's instructors only, not listed for placement even
	// within the org — reserved for future use), "org" (default — any
	// instructor in the owning org may place it), or "platform" (any org may
	// place it; sessions count against the placing org's caps/usage — see
	// docs/debug-labs.md Library open question 1). Never affects a session
	// already running.
	LibraryVisibility string `json:"library_visibility"`
	// BuildID is the lab_builds row this lab's content was published from —
	// nil for every hand-authored lab (the overwhelming majority today).
	// Only set for a lab kind's build (see backend/internal/labkinds); when
	// set, StartSession picks a variant from it and the labkinds registry
	// (keyed by LabType) drives seeding/grading/session-payload/debrief.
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
	Tasks       json.RawMessage `json:"tasks"` // []TaskSnapshot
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
	// PausedAt is when the current pause began; nil unless Status is
	// "paused". Resume folds now()-PausedAt into PausedSeconds and clears it.
	PausedAt     *time.Time `json:"paused_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at"`
	LastActiveAt time.Time  `json:"last_active_at"`
	// EndReason distinguishes an automatic reaper termination (see the
	// EndReasonXxx constants above) from a normal user-driven end/completion,
	// which leaves this nil. Set only by lab.expire_sessions and
	// provisionContainer's own immediate-failure path.
	EndReason *string `json:"end_reason"`
	// ProvisionError holds the underlying failure detail when EndReason is
	// provision_timeout/provision_failed — nil otherwise.
	ProvisionError *string `json:"provision_error,omitempty"`
	// ModuleID is the course_modules placement that launched this session,
	// when started from a course (nil for a standalone/library "try"
	// session). finalizeTaskPass completes THIS module on full completion —
	// not lab_definitions.module_id — so a lab placed in two courses
	// completes the right one in each. See migration 044_course_library.sql.
	ModuleID *string `json:"module_id,omitempty"`
	// VariantKey is the debug-lab structural variant this session was pinned
	// to at StartSession (docs/debug-labs.md Part 2 §B6) — nil for every
	// non-debug lab type. Chosen once, deterministically, from
	// hash(user_id, lab_id) and never changed for the life of the session, so
	// retries, hints, and the debrief all stay consistent with each other.
	VariantKey *string `json:"variant_key,omitempty"`
	// RequiredPassedAt is set once every required task passed under a
	// CompleteOnFinish kind: the session stays active until Finish/deadline.
	RequiredPassedAt *time.Time `json:"required_passed_at,omitempty"`
	// MissionStartedAt is when the student pressed Start on the mission
	// briefing. nil = still on the briefing (the clock has not started). It is
	// set at creation for every session that never shows a briefing: labs
	// without a kind and orgs on the old debug UI.
	MissionStartedAt *time.Time `json:"mission_started_at"`
}

// ─── Pluggable lab kinds (docs/debug-labs.md; backend/internal/labkinds) ────
//
// See labkinds.VariantView for the generic per-variant shape used at
// runtime (seeding, grading, session payload, debrief) — labs.Repo loads a
// lab_build_variants row directly into that type so labs never needs its own
// parallel copy. What's genuinely labs' own is the catalog/library-facing
// summary below.

// LabCatalogEntry is one row of GET /api/labs/catalog — student-safe fields
// plus the caller's best-known status, for any lab that carries a
// lab_catalog_meta row (any lab_type/lab_kind, not just debug — see
// migration 045's header comment). Never root cause/fix/rubric/bundles.
type LabCatalogEntry struct {
	LabID       string   `json:"lab_id"`
	Title       string   `json:"title"`
	LabType     string   `json:"lab_type"`
	Stack       string   `json:"stack"`
	Category    string   `json:"category"`
	Difficulty  string   `json:"difficulty"`
	Skills      []string `json:"skills"`
	MaxDuration int      `json:"max_duration"`
	// Status is "not_started" | "in_progress" | "completed" — the caller's
	// best (most advanced) session status across every attempt at this lab.
	Status string `json:"status"`
	// BestScore is the caller's highest score over completed attempts; nil when none.
	BestScore *int `json:"best_score"`
}

// ActiveLabSession is a lab_sessions row enriched with the lab's title and
// type, for showing a "resume or close" surface across page loads and logins
// without the client having to hold any in-memory launch state.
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
	PerTaskPassRate   json.RawMessage `json:"per_task_pass_rate"` // map[taskID]float64
	ComputedAt        time.Time       `json:"computed_at"`
}

// VerifyTimeout is the exec cap for this task's verification script: the
// authored verify_timeout_seconds clamped to MaxVerifyTimeoutSeconds, or
// DefaultVerifyTimeoutSeconds when unset.
func (t *TaskSnapshot) VerifyTimeout() int {
	switch {
	case t.VerifyTimeoutSeconds <= 0:
		return DefaultVerifyTimeoutSeconds
	case t.VerifyTimeoutSeconds > MaxVerifyTimeoutSeconds:
		return MaxVerifyTimeoutSeconds
	}
	return t.VerifyTimeoutSeconds
}
