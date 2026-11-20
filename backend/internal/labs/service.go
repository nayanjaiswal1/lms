package labs

import (
	"context"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/ratelimit"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/mindforge/backend/internal/courses"
	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/labheartbeat"
	"github.com/mindforge/backend/internal/labimages"
	"github.com/mindforge/backend/internal/labkinds"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/pricing"
	"github.com/mindforge/backend/internal/storage"
	"github.com/redis/go-redis/v9"
)

// VerifyResult is the payload returned to the caller after a task verify attempt.
type VerifyResult struct {
	Passed           bool   `json:"passed"`
	Attempts         int    `json:"attempts"`
	ScoreAdded       int    `json:"score_added"`
	Stdout           string `json:"stdout,omitempty"`
	Stderr           string `json:"stderr,omitempty"`
	SessionCompleted bool   `json:"session_completed"`
}

// RepoPreparer is the optional dependency behind the Batch 3 lab-container
// auto-clone hook — satisfied by *gitlab.Service, nil when GitLab isn't
// configured for this deploy. Defined here (in labs, the consumer) rather
// than imported from internal/gitlab, the same nil-safe-optional-dependency
// shape assessment.New's SandboxRuntime param already uses: PrepareLabRepo
// returns an empty script with a nil error to mean "skip, nothing to clone"
// (no project_team_id on the session, no GitLab connection for this user,
// GitLab not configured at all, etc.) — that is not an error, only a
// non-nil error is. The returned script is run verbatim via the session's
// own container.Exec.
type RepoPreparer interface {
	PrepareLabRepo(ctx context.Context, sessionID, userID, labID string) (script string, err error)
}

type Service struct {
	repo      *Repo
	container ContainerRuntime
	// closer snapshots (student diff) then kills a sandbox on every close path.
	closer        *SandboxCloser
	rdb           *redis.Client
	pool          *pgxpool.Pool
	piston        *labPiston
	coursesSvc    *courses.Service
	repoPreparer  RepoPreparer
	notifications *notifications.Service
	entitlements  *ent.Service
	// labJWTSecret is LAB_TOKEN_SECRET — a secret distinct from JWT_SECRET
	// that MintWSToken signs WS tokens with and that keys
	// DeriveContainerCredential. labproxy holds it, so it must never be able
	// to forge login tokens.
	labJWTSecret string
	// snippetLimiter/snippetDailyLimit meter POST /api/labs/run per user per day.
	snippetLimiter    *ratelimit.Limiter
	snippetDailyLimit int
	// freePoolMax caps concurrent hosted sessions started by free-tier
	// individuals (LABS_FREE_POOL_MAX_CONCURRENT); 0 disables the cap.
	freePoolMax int
	// aiProvider backs RequestHint (hint.go) — the generic lab hint endpoint
	// (docs/labs.md "AI Integration" § Hint System).
	aiProvider ai.LLMProvider
	// bundleStore is the private object store lab-kind (docs/debug-labs.md)
	// workspace/grader bundles are uploaded to and downloaded from — never
	// the public storageClient every other feature uses (see
	// storage.PrivateStore's doc comment). nil when MinIO isn't configured;
	// every lab-kind path checks for that and fails clearly rather than
	// nil-panicking.
	bundleStore storage.PrivateStore
	// gradeTimeout is LABS_GRADE_TIMEOUT: the whole clean-room Check budget
	// (0 = derive from the per-mode constants).
	gradeTimeout time.Duration
}

// NewService wires up the labs service. coursesSvc completes the course module
// wrapping a lab (if any) once its session finishes — see VerifyTask.
// repoPreparer may be nil (GitLab integration not configured for this
// deploy) — see RepoPreparer's own doc comment. notifSvc backs
// notifyRepeatedProvisionFailures (org owners/admins, in-app + email on a
// lab's provisioning circuit breaker tripping). entitlementsSvc backs the
// individual-tier lab_sessions_concurrent/lab_hours quota checks in
// StartSession and the usage accrual in RecordSessionContainerUsage(Batch).
// jwtSecret is LABPROXY_JWT_SECRET — see Service.labJWTSecret's doc comment.
// aiProvider backs RequestHint — see Service.aiProvider's doc comment.
func NewService(repo *Repo, container ContainerRuntime, rdb *redis.Client, pool *pgxpool.Pool, piston *labPiston, coursesSvc *courses.Service, repoPreparer RepoPreparer, notifSvc *notifications.Service, entitlementsSvc *ent.Service, jwtSecret string, aiProvider ai.LLMProvider, bundleStore storage.PrivateStore) *Service {
	return &Service{repo: repo, container: container, closer: NewSandboxCloser(repo, container), rdb: rdb, pool: pool, piston: piston, coursesSvc: coursesSvc, repoPreparer: repoPreparer, notifications: notifSvc, entitlements: entitlementsSvc, labJWTSecret: jwtSecret, snippetLimiter: ratelimit.New(rdb), snippetDailyLimit: DefaultSnippetDailyLimit, aiProvider: aiProvider, bundleStore: bundleStore}
}

// WSTokenType is the wsTokenClaims.Type value labproxy requires. labproxy
// and the main API share LAB_TOKEN_SECRET (distinct from JWT_SECRET) with only the Issuer string distinguishing a lab WS token from
// a main-app access token — a config slip that points both processes at the
// same issuer string would otherwise make an ordinary login token pass
// validateWSToken. A dedicated `typ` claim, checked in addition to Issuer,
// closes that gap: it's a value that only ever appears on a token minted by
// MintWSToken, never on any other token type this codebase issues.
const WSTokenType = "lab_ws"

// WSTokenKeyPrefix keys the Redis registry of live WS tokens; must match
// cmd/labproxy wsTokenKeyPrefix.
const WSTokenKeyPrefix = "lab:wstoken:"

// wsTokenClaims is the JWT payload issued by MintWSToken.
type wsTokenClaims struct {
	SessionID string `json:"session_id"`
	UserID    string `json:"user_id"`
	Type      string `json:"typ"`
	jwt.RegisteredClaims
}

// ─── StartSession ─────────────────────────────────────────────────────────────

// StartSession provisions a new lab session for the given user. Idempotent: a
// non-empty idempotencyKey causes a duplicate request to return the original
// session, but ONLY while that session is still non-terminal — see the
// idempotency-key check below for why a terminal hit falls through to a
// fresh start instead of being returned. When an active session already
// exists for the same user+lab, the existing session is returned rather than
// an error.
// moduleID, when non-nil, is the course_modules placement the student
// launched this session from — recorded on the session so completion
// resolves back to THIS placement (see finalizeTaskPass). Library "try"
// starts and the standalone /api/labs/{labID}/sessions caller pass nil.
func (s *Service) StartSession(ctx context.Context, labID, userID, orgID string, isTest bool, idempotencyKey string, moduleID *string) (*LabSession, error) {
	// 1. Load lab. A course placement (moduleID, already validated by the
	// handler to link to this lab in the caller's org) or an instructor
	// library "try" (isTest) may use a platform-visible lab owned by another
	// org; the standalone path stays same-org only.
	var lab *LabDefinition
	var err error
	if moduleID != nil || isTest {
		lab, err = s.repo.GetLabForPlacement(ctx, labID, orgID)
	} else {
		lab, err = s.repo.GetLab(ctx, labID, orgID)
	}
	if err != nil {
		return nil, fmt.Errorf("labs.StartSession: %w", err)
	}

	// 2. Require a published version before allowing session starts.
	if !lab.IsPublished || lab.PublishedVersionID == nil {
		return nil, ErrLabNotPublished
	}

	// 2b. Work from the config frozen on the published version: lab_definitions
	// is only the current copy a later release overwrites. The release and the
	// version are re-read together under lock inside the transaction below.
	lab, err = s.repo.WithVersionConfig(ctx, s.pool, lab, *lab.PublishedVersionID)
	if err != nil {
		return nil, fmt.Errorf("labs.StartSession: %w", err)
	}

	// 3. Check idempotency key — return the existing session if present AND
	// still non-terminal. The cached session ID lives for 10 minutes
	// (matching typical client retry/backoff windows), but a session's own
	// lifecycle is usually much shorter than that: it's entirely possible to
	// start, finish, and end a short lab well within the same 10-minute
	// window. Returning a completed/expired/failed session here would hand
	// the caller a dead container_id it can never reconnect to — the
	// idempotency cache exists to dedupe an in-flight start, not to resurrect
	// one that already ran its course. A terminal hit clears the stale key
	// and falls through to provisioning a genuinely new session instead.
	// Namespaced by org and user so a guessed key can never resolve to another
	// user's session.
	idemKey := "lab:idem:" + orgID + ":" + userID + ":" + idempotencyKey
	if idempotencyKey != "" {
		if val, redisErr := s.rdb.Get(ctx, idemKey).Result(); redisErr == nil && val != "" {
			existing, err := s.repo.GetSessionByID(ctx, val)
			if err != nil && !errors.Is(err, ErrNotFound) {
				return nil, fmt.Errorf("labs.Service.StartSession: resolve idempotency: %w", err)
			}
			if err == nil && existing.UserID == userID && isNonTerminalStatus(existing.Status) {
				return existing, nil
			}
			// Session is terminal, or the row is simply gone — either way the
			// cached ID no longer points at anything worth returning.
			if delErr := s.rdb.Del(ctx, idemKey).Err(); delErr != nil {
				slog.Warn("labs.Service.StartSession: clear stale idempotency key", "error", delErr)
			}
		}
	}

	// 4. Load org config (falls back to platform defaults on missing row).
	orgCfg, err := s.repo.GetOrgConfig(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: get org config: %w", err)
	}

	// 4c. Circuit breaker: refuse new sessions for a lab that's been failing
	// to provision repeatedly (broken image/setup_script) instead of letting
	// every student's retry burn another doomed container on the Docker
	// host. Instructor test sessions bypass this — that's exactly how the
	// instructor is expected to diagnose and fix the lab.
	if !isTest {
		failures, err := s.repo.CountRecentProvisionFailures(ctx, labID, ProvisionFailureCircuitBreakerWindow)
		if err != nil {
			return nil, fmt.Errorf("labs.Service.StartSession: count recent provision failures: %w", err)
		}
		if failures >= ProvisionFailureCircuitBreakerThreshold {
			s.notifyRepeatedProvisionFailures(context.Background(), labID, orgID)
			return nil, ErrLabProvisioningUnstable
		}
	}

	// 4d. Pluggable lab kinds (backend/internal/labkinds): pin one of the
	// build's verified variants, deterministically per (user, lab), so the
	// insert below records it atomically with the session row.
	var variantKey *string
	if _, isKind := kindFor(lab); isKind {
		vk, err := s.choosePinnedVariant(ctx, lab, userID)
		if err != nil {
			return nil, fmt.Errorf("labs.StartSession: %w", err)
		}
		variantKey = &vk
	}

	// 5. Advisory lock + concurrency checks + insert — all in one transaction.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Hold a transaction-scoped advisory lock keyed on the org. Any concurrent
	// StartSession call for the same org blocks here until the first commits.
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1)::bigint)", orgID); err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: advisory lock: %w", err)
	}

	// 4b. Pin the published version and the active release together (see
	// pinStart), then apply the image rules to the config being pinned.
	versionID, releaseID, lab, err := s.pinStart(ctx, tx, lab)
	if err != nil {
		return nil, fmt.Errorf("labs.StartSession: %w", err)
	}
	if !s.imageAllowed(orgCfg, lab.Environment) {
		return nil, ErrImageNotAllowed
	}
	// A tenant bundle may only run platform images (labimages), whatever the org's own allowlist says.
	if releaseID != nil {
		tenant, err := servable.IsTenant(ctx, tx, *releaseID)
		if err != nil {
			return nil, fmt.Errorf("labs.StartSession: %w", err)
		}
		if tenant && !labimages.Allowed(lab.Environment) {
			return nil, ErrImageNotAllowed
		}
	}

	freeTier := false
	if !isTest {
		var orgCount int
		if err := tx.QueryRow(ctx,
			"SELECT COUNT(*) FROM lab_sessions WHERE org_id=$1 AND status IN ('provisioning','running','paused')",
			orgID,
		).Scan(&orgCount); err != nil {
			return nil, fmt.Errorf("labs.Service.StartSession: count org sessions: %w", err)
		}
		if orgCount >= orgCfg.MaxConcurrentSessions {
			return nil, ErrCapacityReached
		}

		// Individual-plan quota: how many *distinct* labs this user may run
		// at once. Defaults to 1 (the org-account behavior below, and every
		// account before pricing tiers existed) unless the account is an
		// individual account (see entitlements.Service.ResolveAccount) whose
		// tier grants more — see docs/entitlements.md §2's Individual matrix
		// ("2 sessions at once" / "3 sessions at once" for Plus/Pro).
		accountID, tierID, audience, err := s.entitlements.ResolveAccount(ctx, userID, orgID)
		if err != nil {
			return nil, fmt.Errorf("labs.Service.StartSession: resolve account tier: %w", err)
		}
		concurrentLimit := 1
		freeTier = audience == pricing.AudienceIndividual && tierID == FreeTierID
		if audience == pricing.AudienceIndividual {
			if limit, _, found, err := s.entitlements.QuotaLimit(ctx, tierID, "lab_sessions_concurrent"); err != nil {
				return nil, fmt.Errorf("labs.Service.StartSession: concurrent quota: %w", err)
			} else if found {
				concurrentLimit = limit
			}

			// Monthly lab-hours quota — pre-flight only: the real duration
			// isn't known until the session ends (RecordSessionContainerUsage
			// accrues it there). Org accounts have no lab_hours row (org
			// tiers keep their existing org_lab_config caps instead), so
			// this is skipped entirely for them.
			if hoursLimit, _, found, err := s.entitlements.QuotaLimit(ctx, tierID, "lab_hours"); err != nil {
				return nil, fmt.Errorf("labs.Service.StartSession: hours quota: %w", err)
			} else if found {
				usedSeconds, err := s.entitlements.MonthlySecondsUsed(ctx, accountID, "lab_hours")
				if err != nil {
					return nil, fmt.Errorf("labs.Service.StartSession: hours used: %w", err)
				}
				if usedSeconds >= int64(hoursLimit)*3600 {
					return nil, ErrPlanQuotaExceeded
				}
			}
		}

		// Starting the same lab again is still allowed below (it resumes the
		// existing session) — this only blocks starting *distinct* labs
		// beyond concurrentLimit while they're active.
		var otherActiveCount int
		if err := tx.QueryRow(ctx,
			`SELECT COUNT(*) FROM lab_sessions
			 WHERE user_id=$1 AND lab_id<>$2 AND status IN ('provisioning','running','paused')`,
			userID, labID,
		).Scan(&otherActiveCount); err != nil {
			return nil, fmt.Errorf("labs.Service.StartSession: check other active session: %w", err)
		}
		if otherActiveCount >= concurrentLimit {
			return nil, ErrUserHasActiveSession
		}
	}

	// Return the existing active session if one is found — no error for the caller.
	var activeSessionID string
	scanErr := tx.QueryRow(ctx,
		"SELECT id FROM lab_sessions WHERE user_id=$1 AND lab_id=$2 AND status IN ('provisioning','running','paused') LIMIT 1",
		userID, labID,
	).Scan(&activeSessionID)
	if scanErr == nil {
		existing, err := s.repo.GetSessionByID(ctx, activeSessionID)
		if err != nil {
			return nil, fmt.Errorf("labs.Service.StartSession: fetch active session: %w", err)
		}
		return existing, nil
	}
	if !errors.Is(scanErr, pgx.ErrNoRows) {
		return nil, fmt.Errorf("labs.Service.StartSession: check active session: %w", scanErr)
	}

	// Free-pool cap: bounds what the free tier can cost on a fixed lab host.
	// After the resume path above so a free user can always return to their
	// own running session; the org advisory lock held here serialises the
	// count with the insert below.
	if freeTier && s.freePoolMax > 0 {
		var freeActive int
		if err := tx.QueryRow(ctx,
			`SELECT COUNT(*) FROM lab_sessions s
			 JOIN users u ON u.id = s.user_id
			 JOIN lab_definitions l ON l.id = s.lab_id
			 WHERE s.org_id = $1 AND u.tier_id = $2 AND s.is_test = false
			   AND l.lab_type <> $3 AND s.status IN ('provisioning','running')`,
			orgID, FreeTierID, LabTypeCode,
		).Scan(&freeActive); err != nil {
			return nil, fmt.Errorf("labs.Service.StartSession: count free-pool sessions: %w", err)
		}
		if freeActive >= s.freePoolMax {
			// Own connection: tx rolls back on this return. Best-effort, it
			// feeds the queue-wait metric only.
			if _, err := s.pool.Exec(ctx,
				`INSERT INTO lab_capacity_rejections (user_id, org_id) VALUES ($1, $2)`, userID, orgID,
			); err != nil {
				slog.Warn("labs.Service.StartSession: record capacity rejection", "error", err)
			}
			return nil, ErrFreePoolFull
		}
	}

	// expires_at is the HARD wall-clock deadline described in docs/labs.md:
	// min(lab.max_duration, org.max_session_duration). Using the org cap
	// alone (the previous behavior) let every lab run for up to the org's
	// full 120-minute ceiling regardless of what the instructor actually
	// configured — a 30-minute lab silently held its container 4x longer
	// than intended.
	sessionMinutes := min(lab.MaxDuration, orgCfg.MaxSessionDuration)
	now := time.Now()
	expiresAt := now.Add(time.Duration(sessionMinutes) * time.Minute)
	// Only mission-mode sessions wait for a Start press; every other session
	// counts as started from creation.
	var missionStartedAt *time.Time
	if _, hasKind := kindFor(lab); !missionOn(hasKind, orgCfg.DebugUI) {
		missionStartedAt = &now
	}
	session, err := s.repo.CreateSession(ctx, tx, CreateSessionParams{
		MissionStartedAt: missionStartedAt,
		ReleaseID:        releaseID,
		LabID:            labID,
		TaskVersionID:    versionID,
		UserID:           userID,
		OrgID:            orgID,
		ExpiresAt:        expiresAt,
		IsTest:           isTest,
		ModuleID:         moduleID,
		VariantKey:       variantKey,
	})
	if err != nil {
		if errors.Is(err, ErrSessionActive) {
			// Unique index fired concurrently — fetch the winner.
			existing, err := s.repo.GetActiveSessionForLab(ctx, userID, labID)
			if err != nil {
				return nil, fmt.Errorf("labs.Service.StartSession: resolve race: %w", err)
			}
			return existing, nil
		}
		return nil, fmt.Errorf("labs.Service.StartSession: create session: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: commit: %w", err)
	}

	// 6. Persist idempotency key for 10 minutes.
	if idempotencyKey != "" {
		if err := s.rdb.Set(ctx, idemKey, session.ID, 10*time.Minute).Err(); err != nil {
			slog.Error("labs.Service.StartSession: store idempotency key", "error", err)
		}
	}

	// 7. Code-type labs need no container — mark running immediately.
	//    All other types provision a Docker container asynchronously.
	if lab.LabType == LabTypeCode {
		if err := s.repo.UpdateSessionStatus(ctx, session.ID, SessionStatusRunning); err != nil {
			slog.Error("labs.Service.StartSession: set code lab running", "session_id", session.ID, "error", err)
		}
		session.Status = SessionStatusRunning
	} else {
		go s.provisionContainer(context.Background(), session, lab)
	}

	return session, nil
}

// pinStart resolves, inside the start transaction, the task version and the
// bundle release a new session is pinned to. A shared advisory lock on the
// course (the one Activate takes exclusively) plus FOR SHARE on the lab and
// course rows makes the pair one consistent read: an activation either
// committed before it or waits until this transaction ends, so a session never
// pairs release N's version with release N+1's course. A yanked release is
// refused by servable.Resolve here and, for the race that remains, by the
// lab_sessions trigger (which reads the release FOR SHARE). The returned lab
// carries the pinned version's config.
func (s *Service) pinStart(ctx context.Context, tx pgx.Tx, lab *LabDefinition) (string, *string, *LabDefinition, error) {
	var releaseID *string
	var publishedID *string
	var published bool
	if lab.CourseID != nil {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended($1, 0))`, *lab.CourseID); err != nil {
			return "", nil, nil, fmt.Errorf("pinStart: lock course: %w", err)
		}
		if err := tx.QueryRow(ctx, `SELECT l.published_version_id::text, l.is_published
			FROM lab_definitions l JOIN courses c ON c.id = l.course_id
			WHERE l.id = $1 FOR SHARE OF l, c`, lab.ID).Scan(&publishedID, &published); err != nil {
			return "", nil, nil, fmt.Errorf("pinStart: read lab: %w", err)
		}
		var err error
		if releaseID, err = servable.Resolve(ctx, tx, *lab.CourseID); err != nil {
			return "", nil, nil, fmt.Errorf("pinStart: %w", err)
		}
	} else if err := tx.QueryRow(ctx, `SELECT published_version_id::text, is_published FROM lab_definitions WHERE id = $1 FOR SHARE`, lab.ID).Scan(&publishedID, &published); err != nil {
		return "", nil, nil, fmt.Errorf("pinStart: read lab: %w", err)
	}
	if !published || publishedID == nil {
		return "", nil, nil, ErrLabNotPublished
	}
	if lab.PublishedVersionID == nil || *lab.PublishedVersionID != *publishedID {
		var err error
		if lab, err = s.repo.WithVersionConfig(ctx, tx, lab, *publishedID); err != nil {
			return "", nil, nil, fmt.Errorf("pinStart: %w", err)
		}
		lab.PublishedVersionID = publishedID
	}
	return *publishedID, releaseID, lab, nil
}

// provisionContainer runs in a goroutine. It acquires a sandbox — pre-warmed
// from the pool when one is available, cold-started otherwise — applies the
// lab's own layer to it, records the coordinates in the DB, and publishes a
// readiness event via Redis.
//
// Both acquisition paths converge on the SAME preparation step. That is the
// point of the design: a warm sandbox and a freshly started one are the same
// generic container by the time prepareLabEnvironment sees them, differing only
// in who already paid the image's boot cost. Keeping one preparation path is
// what stops warm-claimed and cold-started sessions from drifting into subtly
// different environments — the failure mode that makes a pool bug reproduce for
// one student in twenty and nobody else.
func (s *Service) provisionContainer(ctx context.Context, session *LabSession, lab *LabDefinition) {
	// ProvisionTimeoutSeconds bounds the container work only. Everything that
	// REPORTS the outcome stays on the caller's uncancelled ctx: reporting on
	// provisionCtx meant that whenever provisioning ran out its budget,
	// fail()'s UpdateSessionFailed and its "failed" publish BOTH returned
	// "context deadline exceeded" — so nothing reached the SSE stream
	// WaitForReadiness holds open for the browser, the row stayed
	// 'provisioning', and the student's launch spinner hung with no signal at
	// all until the reaper flipped it ProvisionReapGraceSeconds later. A
	// timeout must never be able to suppress the report of its own expiry.
	provisionCtx, cancel := context.WithTimeout(ctx, ProvisionTimeoutSeconds*time.Second)
	defer cancel()

	fail := func(stage string, err error) {
		slog.Error("labs.Service.provisionContainer: "+stage, "session_id", session.ID, "error", err)
		endReason, errText := provisionFailure(err)
		if updateErr := s.repo.UpdateSessionFailed(ctx, session.ID, endReason, &errText); updateErr != nil {
			slog.Error("labs.Service.provisionContainer: mark failed", "session_id", session.ID, "error", updateErr)
		}
		// Only a broken lab counts toward the repeated-failure alert, not a full node.
		if endReason == EndReasonProvisionFailed {
			s.notifyRepeatedProvisionFailures(context.Background(), session.LabID, session.OrgID)
		}
		if pubErr := s.rdb.Publish(ctx, "lab:events:"+session.ID, "failed").Err(); pubErr != nil {
			slog.Error("labs.Service.provisionContainer: publish failed", "session_id", session.ID, "error", pubErr)
		}
	}

	containerID, containerHost, err := s.acquireSandbox(provisionCtx, session, lab)
	if err != nil {
		fail("acquire sandbox", err)
		return
	}

	if err := s.prepareLabEnvironment(provisionCtx, containerID, lab, session); err != nil {
		// The sandbox is unusable and unclaimable by anyone else — it is
		// already bound to this session's row — so remove it rather than leave
		// it for the orphan sweep.
		_ = s.container.Kill(context.Background(), containerID)
		fail("prepare lab environment", err)
		return
	}

	if err := s.repo.UpdateSessionRunning(ctx, session.ID, containerID, containerHost); err != nil {
		slog.Error("labs.Service.provisionContainer: update running", "session_id", session.ID, "error", err)
	}
	s.runRepoClone(ctx, session, containerID)
	if err := s.rdb.Publish(ctx, "lab:events:"+session.ID, "ready").Err(); err != nil {
		slog.Error("labs.Service.provisionContainer: publish ready", "session_id", session.ID, "error", err)
	}
}

// provisionFailure maps a provisioning error to the session's end reason and the text stored with it. A
// sandbox the cluster had no room for gets the student-facing NoCapacityMessage; anything else keeps its detail.
func provisionFailure(err error) (endReason, detail string) {
	if errors.Is(err, ErrUnschedulable) {
		return EndReasonNoCapacity, NoCapacityMessage
	}
	return EndReasonProvisionFailed, err.Error()
}

// acquireSandbox returns a running, image-ready sandbox for the session: a
// claimed warm one when the pool has a live container of this image, otherwise
// a freshly started one waited through its readiness probe.
//
// It does NOT apply anything lab-specific — see prepareLabEnvironment.
func (s *Service) acquireSandbox(ctx context.Context, session *LabSession, lab *LabDefinition) (containerID, containerHost string, err error) {
	// Warm-pool fast path. Only first provisions (reset_count 0) qualify: a
	// reset means "give me a clean sandbox", and a reset user already waited
	// once. Images flagged SkipPreWarm are never in the pool at all, so asking
	// is pure latency.
	if session.ResetCount == 0 && !s.container.Classify(lab.Environment).SkipPreWarm {
		warm, claimErr := s.repo.ClaimWarmContainer(ctx, lab.Environment, session.ID)
		if claimErr != nil {
			// A pool read failing must not fail the session — cold start is
			// always a correct fallback, just slower.
			slog.Error("labs.Service.acquireSandbox: claim warm", "session_id", session.ID, "error", claimErr)
		} else if warm != nil {
			if s.container.IsRunning(ctx, warm.ContainerID) && ProbeContainerReady(ctx, s.container, warm.ContainerID) {
				// A warm container is created long before any session (and
				// so any session_id to derive a credential from) exists —
				// see writeTTYDCredential's doc comment — so this claim is
				// the earliest point it can be set. Failing the credential
				// write is treated the same as a spoiled container: a
				// session must never run against a sandbox whose ttyd
				// might still be reachable unauthenticated.
				if credErr := writeContainerCredentials(ctx, s.container, warm.ContainerID, session.ID, s.labJWTSecret); credErr != nil {
					slog.Error("labs.Service.acquireSandbox: write ttyd credential on claimed warm container, cold-starting",
						"session_id", session.ID, "warm_id", warm.ID, "error", credErr)
					if delErr := s.repo.DeleteWarmContainer(ctx, warm.ID); delErr != nil {
						slog.Error("labs.Service.acquireSandbox: delete dead warm row", "warm_id", warm.ID, "error", delErr)
					}
					_ = s.container.Kill(ctx, warm.ContainerID)
				} else {
					return warm.ContainerID, warm.ContainerHost, nil
				}
			} else {
				// Alive-but-not-ready counts as spoiled too: something inside
				// died while the container idled in the pool, and waiting on
				// it would cost the student more than the cold start they
				// were spared.
				slog.Warn("labs.Service.acquireSandbox: warm container unusable at claim, cold-starting",
					"session_id", session.ID, "warm_id", warm.ID)
				if delErr := s.repo.DeleteWarmContainer(ctx, warm.ID); delErr != nil {
					slog.Error("labs.Service.acquireSandbox: delete dead warm row", "warm_id", warm.ID, "error", delErr)
				}
				_ = s.container.Kill(ctx, warm.ContainerID)
			}
		}
	}

	containerID, containerHost, err = s.container.Start(ctx, session.ID, session.ResetCount, lab.Environment)
	if err != nil {
		return "", "", fmt.Errorf("labs.Service.acquireSandbox: start container: %w", err)
	}
	// Written before WaitContainerReady: readiness (ReadinessProbePath) never
	// depends on ttyd, but entrypoint.sh refuses to start ttyd at all until
	// this file exists (see writeTTYDCredential), so setting it as early as
	// possible minimizes how long the container sits with no terminal
	// listener yet.
	if credErr := writeContainerCredentials(ctx, s.container, containerID, session.ID, s.labJWTSecret); credErr != nil {
		_ = s.container.Kill(context.Background(), containerID)
		return "", "", fmt.Errorf("labs.Service.acquireSandbox: write ttyd credential: %w", credErr)
	}
	if _, err := WaitContainerReady(ctx, s.container, containerID); err != nil {
		_ = s.container.Kill(context.Background(), containerID)
		return "", "", fmt.Errorf("labs.Service.acquireSandbox: %w", err)
	}
	return containerID, containerHost, nil
}

// prepareLabEnvironment applies the one thing that makes a generic sandbox this
// lab's sandbox: its setup_script, which the content pipeline has already
// prefixed with a heredoc write per starter file (see
// contentpipeline/generator.buildSetupScript).
//
// This runs at CLAIM time, not at warm time. That single move is what lets one
// pool serve every lab sharing an image: what a warm container pre-pays is the
// image's boot, which is identical for all of them, while the lab's own layer
// is cheap (file writes and an assertion or two) and belongs to whichever
// session actually turns up.
//
// A setup failure is fatal to the session by design — a lab whose starter files
// did not land is a broken lab, and handing the student a terminal into a
// half-prepared sandbox wastes their attempt on a problem that is not theirs.
func (s *Service) prepareLabEnvironment(ctx context.Context, containerID string, lab *LabDefinition, session *LabSession) error {
	// A lab kind's pristine workspace bundle lands first, so its setup_script
	// (readiness probe etc.) runs against the seeded workspace.
	if _, isKind := kindFor(lab); isKind {
		if err := s.seedKindWorkspace(ctx, containerID, lab, session); err != nil {
			return fmt.Errorf("labs.Service.prepareLabEnvironment: %w", err)
		}
	}
	if lab.SetupScript == nil || strings.TrimSpace(*lab.SetupScript) == "" {
		return nil
	}
	stdout, stderr, exitCode, err := s.container.ExecSetup(ctx, containerID, *lab.SetupScript, SetupScriptTimeoutSeconds)
	if err != nil {
		return fmt.Errorf("labs.Service.prepareLabEnvironment: exec setup_script: %w", err)
	}
	if exitCode != 0 {
		detail := strings.TrimSpace(stderr)
		if detail == "" {
			detail = strings.TrimSpace(stdout)
		}
		return fmt.Errorf("labs.Service.prepareLabEnvironment: setup_script exited %d: %s", exitCode, detail)
	}
	return nil
}

// notifyRepeatedProvisionFailures checks whether labID has crossed
// ProvisionFailureCircuitBreakerThreshold failures within
// ProvisionFailureCircuitBreakerWindow and, if so, notifies the org's
// owners/admins (in-app + email) so a broken lab image or setup_script gets
// human attention instead of silently eating every student's attempt.
// Called from two places — StartSession's circuit-breaker gate (a session
// was just refused) and provisionContainer's failure path (a session just
// failed) — both pass context.Background() since neither wants the
// notification's own success to depend on (or block) the caller's request
// lifecycle. DedupeKey is bucketed to one email per admin per window, so a
// lab hammered by retries for hours doesn't re-notify on every single
// failure — notifications.Service's UNIQUE(user_id, dedupe_key) does the
// collapsing, no extra state needed here.
func (s *Service) notifyRepeatedProvisionFailures(ctx context.Context, labID, orgID string) {
	if s.notifications == nil {
		return
	}

	failures, err := s.repo.CountRecentProvisionFailures(ctx, labID, ProvisionFailureCircuitBreakerWindow)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: count failures", "lab_id", labID, "error", err)
		return
	}
	if failures < ProvisionFailureCircuitBreakerThreshold {
		return
	}

	lab, err := s.repo.GetLab(ctx, labID, orgID)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: get lab", "lab_id", labID, "error", err)
		return
	}

	recipients, err := s.repo.OrgOwnersAndAdmins(ctx, orgID)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: get recipients", "org_id", orgID, "error", err)
		return
	}
	if len(recipients) == 0 {
		return
	}

	windowBucket := time.Now().UTC().Truncate(ProvisionFailureCircuitBreakerWindow).Unix()
	body := fmt.Sprintf(
		"\"%s\" has failed to provision %d times in the last %s and is temporarily blocked from starting new sessions until fixed. Check the lab's image and setup_script.",
		lab.Title, failures, ProvisionFailureCircuitBreakerWindow,
	)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: begin tx", "error", err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = s.notifications.NotifyMany(ctx, tx, notifications.New{
		OrgID:      orgID,
		Type:       "lab_provisioning_unstable",
		Title:      fmt.Sprintf("Lab \"%s\" is repeatedly failing to start", lab.Title),
		Body:       &body,
		EntityType: strPtr("lab_definition"),
		EntityID:   &labID,
		Priority:   notifications.PriorityHigh,
		DedupeKey:  fmt.Sprintf("lab-provision-incident:%s:%d", labID, windowBucket),
		AlsoEmail:  true,
	}, recipients)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: notify", "lab_id", labID, "error", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: commit", "error", err)
	}
}

func strPtr(s string) *string { return &s }

// repoCloneTimeoutSec bounds how long the auto-clone script may run inside
// the container before runRepoClone gives up and marks the session
// repo_clone_status='failed' — a slow or hung clone must never block the
// student from getting a working terminal (the "ready" publish still fires
// right after this returns, on both provisionContainer paths).
const repoCloneTimeoutSec = 45

// runRepoClone is the Batch 3 lab-container auto-clone hook: if a
// RepoPreparer is configured, ask it for a clone script and run it inside
// the session's own container before the student ever sees it. A nil
// RepoPreparer, an empty script (RepoPreparer's own "nothing to clone"
// signal — no project_team_id on this session, no GitLab connection for
// this user, etc.), or a script that fails to run all record
// repo_clone_status accordingly but never fail the session itself — per
// kind-herding-cookie.md §5, a broken clone must still hand the student a
// working terminal.
func (s *Service) runRepoClone(ctx context.Context, session *LabSession, containerID string) {
	if s.repoPreparer == nil {
		if err := s.repo.UpdateSessionRepoClone(ctx, session.ID, RepoCloneStatusSkipped, nil); err != nil {
			slog.Error("labs.Service.runRepoClone: record skipped (no preparer)", "session_id", session.ID, "error", err)
		}
		return
	}

	script, err := s.repoPreparer.PrepareLabRepo(ctx, session.ID, session.UserID, session.LabID)
	if err != nil {
		msg := err.Error()
		if updErr := s.repo.UpdateSessionRepoClone(ctx, session.ID, RepoCloneStatusFailed, &msg); updErr != nil {
			slog.Error("labs.Service.runRepoClone: record failed (prepare)", "session_id", session.ID, "error", updErr)
		}
		slog.Error("labs.Service.runRepoClone: prepare lab repo failed", "session_id", session.ID, "error", err)
		return
	}
	if script == "" {
		if err := s.repo.UpdateSessionRepoClone(ctx, session.ID, RepoCloneStatusSkipped, nil); err != nil {
			slog.Error("labs.Service.runRepoClone: record skipped (nothing to clone)", "session_id", session.ID, "error", err)
		}
		return
	}

	// Bound the exec itself here rather than inheriting whatever budget the
	// caller had left: repoCloneTimeoutSec is enforced by a `timeout` inside
	// the container, which does nothing if the docker exec never returns at
	// the CLI level. The surrounding status writes deliberately stay on ctx
	// so a clone that does blow this budget still records why.
	cloneCtx, cancelClone := context.WithTimeout(ctx, (repoCloneTimeoutSec+15)*time.Second)
	defer cancelClone()

	_, stderr, exitCode, execErr := s.container.Exec(cloneCtx, containerID, script, repoCloneTimeoutSec)
	if execErr != nil {
		msg := execErr.Error()
		if updErr := s.repo.UpdateSessionRepoClone(ctx, session.ID, RepoCloneStatusFailed, &msg); updErr != nil {
			slog.Error("labs.Service.runRepoClone: record failed (exec)", "session_id", session.ID, "error", updErr)
		}
		slog.Error("labs.Service.runRepoClone: exec clone script failed", "session_id", session.ID, "error", execErr)
		return
	}
	if exitCode != 0 {
		msg := fmt.Sprintf("clone script exited %d: %s", exitCode, stderr)
		if updErr := s.repo.UpdateSessionRepoClone(ctx, session.ID, RepoCloneStatusFailed, &msg); updErr != nil {
			slog.Error("labs.Service.runRepoClone: record failed (exit code)", "session_id", session.ID, "error", updErr)
		}
		return
	}

	if err := s.repo.UpdateSessionRepoClone(ctx, session.ID, RepoCloneStatusCloned, nil); err != nil {
		slog.Error("labs.Service.runRepoClone: record cloned", "session_id", session.ID, "error", err)
	}
}

// ─── GetSession ───────────────────────────────────────────────────────────────

// GetSession loads a session and its task completions. The user_id check in
// GetSession enforces IDOR protection.
func (s *Service) GetSession(ctx context.Context, sessionID, userID string) (*LabSession, []LabTaskCompletion, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.GetSession: %w", err)
	}
	completions, err := s.repo.GetTaskCompletions(ctx, sessionID)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.Service.GetSession: completions: %w", err)
	}
	return session, completions, nil
}

// ─── ListActiveSessions ────────────────────────────────────────────────────────

// ListActiveSessions returns the user's currently active lab sessions across
// all labs, so the frontend can show a persistent resume/end surface that
// survives a page refresh or a fresh login.
func (s *Service) ListActiveSessions(ctx context.Context, userID string) ([]ActiveLabSession, error) {
	sessions, err := s.repo.ListActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.ListActiveSessions: %w", err)
	}
	return sessions, nil
}

// ─── MintWSToken ──────────────────────────────────────────────────────────────

// MintWSToken issues a short-lived JWT for authenticating the WebSocket
// connection to the in-browser terminal. The token is stored in Redis so the
// terminal proxy can verify it independently.
func (s *Service) MintWSToken(ctx context.Context, sessionID, userID, jwtSecret, jwtIssuer string) (string, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return "", fmt.Errorf("labs.MintWSToken: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return "", fmt.Errorf("labs.MintWSToken: %w", err)
	}
	// Minting a WS token is the one action guaranteed to happen before every
	// terminal (re)connect and every preview (re)load — the frontend always
	// calls this to get a fresh token first (tokens are 5-minute JWTs; see
	// use-lab-terminal.ts / use-lab-preview.ts). That makes it the natural,
	// single place to resume a paused container: by the time the client
	// dials labproxy, the session is already 'running' and the container is
	// already unpaused, so labproxy itself never needs Docker/K8s API access
	// to do this — see cmd/labproxy's proxy.go/preview.go, which now just
	// reject a still-paused session rather than attempting their own resume.
	if session.Status == SessionStatusPaused {
		if err := s.ensureContainerResumed(ctx, session); err != nil {
			return "", fmt.Errorf("labs.Service.MintWSToken: resume: %w", err)
		}
	}
	// requireSessionLive alone also accepts 'provisioning' (no container yet
	// — nothing for the proxy to dial); the pause branch above only advances
	// 'paused' to 'running', so anything still not 'running' at this point
	// (i.e. 'provisioning') is rejected explicitly rather than handed a token
	// for a container that doesn't exist.
	if session.Status != SessionStatusRunning {
		return "", ErrSessionNotRunning
	}

	now := time.Now()
	claims := wsTokenClaims{
		SessionID: sessionID,
		UserID:    userID,
		Type:      WSTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    jwtIssuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("labs.Service.MintWSToken: sign: %w", err)
	}

	// Stored so labproxy can verify the token independently — a second
	// factor alongside the JWT signature, checked on every WS upgrade and
	// preview request (see cmd/labproxy's validateWSToken callers). The
	// session's DB status is still the authoritative revocation source (an
	// ended session's WS connections and preview requests are rejected the
	// moment status leaves 'running', regardless of token validity) — this
	// registry additionally lets a single leaked token be revoked with one
	// DEL, without waiting on or affecting the session it belongs to.
	// A token that cannot be registered would be rejected by labproxy anyway, so
	// fail the mint instead of handing out a token that can never connect.
	if err := s.rdb.Set(ctx, WSTokenKeyPrefix+tokenStr, sessionID, 5*time.Minute).Err(); err != nil {
		return "", fmt.Errorf("labs.Service.MintWSToken: register token: %w", err)
	}

	return tokenStr, nil
}

// ─── EndSession ───────────────────────────────────────────────────────────────

// EndSession terminates an active session — the student's "Finish" (or an
// abandon). It computes whether all required
// (non-optional) tasks were passed and marks the session completed or expired
// accordingly.
func (s *Service) EndSession(ctx context.Context, sessionID, userID string) error {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.EndSession: %w", err)
	}

	switch session.Status {
	case SessionStatusCompleted, SessionStatusExpired, SessionStatusFailed, SessionStatusTerminatedAbuse:
		return ErrSessionTerminal
	}

	// Load the frozen task list from the pinned version to compute required tasks.
	tasks, err := s.repo.GetPublishedVersion(ctx, session.TaskVersionID)
	if err != nil {
		return fmt.Errorf("labs.Service.EndSession: get task version: %w", err)
	}

	nonOptionalIDs := make([]string, 0, len(tasks))
	for _, t := range tasks {
		if !t.IsOptional {
			nonOptionalIDs = append(nonOptionalIDs, t.ID)
		}
	}

	passedCount, err := s.repo.CountPassedNonOptionalTasks(ctx, s.pool, sessionID, nonOptionalIDs)
	if err != nil {
		return fmt.Errorf("labs.Service.EndSession: count passed: %w", err)
	}

	terminalStatus := SessionStatusExpired
	if len(nonOptionalIDs) == 0 || passedCount >= len(nonOptionalIDs) {
		terminalStatus = SessionStatusCompleted
	}

	// Lab kinds capture the student's diff for the debrief while the sandbox
	// is still alive — it is killed right after this.
	if terminalStatus == SessionStatusCompleted {
		s.closer.Snapshot(ctx, session)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("labs.Service.EndSession: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if terminalStatus == SessionStatusCompleted {
		if _, err := s.repo.UpdateSessionCompleted(ctx, tx, sessionID); err != nil {
			return fmt.Errorf("labs.Service.EndSession: update completed: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx, "UPDATE lab_sessions SET status='expired' WHERE id=$1", sessionID); err != nil {
			return fmt.Errorf("labs.Service.EndSession: update expired: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("labs.Service.EndSession: commit: %w", err)
	}

	// completed_at is now committed (for the completed branch; the expired
	// branch has none, so the usage query falls back to now() — see
	// RecordSessionContainerUsage), so the billed duration is accurate as of
	// this point.
	if err := s.repo.RecordSessionContainerUsage(ctx, sessionID); err != nil {
		slog.Error("labs.Service.EndSession: record usage", "session_id", sessionID, "error", err)
	}

	if session.ContainerID != nil {
		go s.container.Kill(context.Background(), *session.ContainerID)
	}

	return nil
}

// ─── ResetSession ─────────────────────────────────────────────────────────────

// ResetSession clears all task completions and zeroes the session score,
// consuming one of the lab's allowed resets. For container-backed lab types
// this ALSO re-provisions the container (docs/labs.md: "staged: new
// container healthy before old is killed") — a student's polluted
// filesystem/services otherwise survive a "reset" untouched, since every
// task's verification_script checks real container state. Code labs have no
// container to touch and only reset the scoreboard.
func (s *Service) ResetSession(ctx context.Context, sessionID, userID string) (*LabSession, []LabTaskCompletion, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.ResetSession: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return nil, nil, fmt.Errorf("labs.ResetSession: %w", err)
	}
	if session.Status != SessionStatusRunning && session.Status != SessionStatusPaused {
		return nil, nil, ErrSessionNotRunning
	}

	lab, err := s.repo.GetLabForSession(ctx, session)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.Service.ResetSession: get lab: %w", err)
	}
	if session.ResetCount >= lab.MaxResets {
		return nil, nil, ErrMaxResetsReached
	}

	if lab.LabType == LabTypeCode {
		return s.resetCodeSession(ctx, session, userID)
	}
	return s.resetContainerSession(ctx, session, lab, userID)
}

// resetCodeSession is ResetSession's path for code labs: no container
// exists, so only the scoreboard resets.
func (s *Service) resetCodeSession(ctx context.Context, session *LabSession, userID string) (*LabSession, []LabTaskCompletion, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.Service.resetCodeSession: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := s.repo.ResetTaskCompletions(ctx, tx, session.ID); err != nil {
		return nil, nil, err
	}
	if err := s.repo.ZeroSessionScore(ctx, tx, session.ID); err != nil {
		return nil, nil, err
	}
	if _, err := tx.Exec(ctx,
		"UPDATE lab_sessions SET reset_count = reset_count + 1 WHERE id=$1", session.ID,
	); err != nil {
		return nil, nil, fmt.Errorf("labs.Service.resetCodeSession: increment reset: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("labs.Service.resetCodeSession: commit: %w", err)
	}

	refreshed, err := s.repo.GetSession(ctx, session.ID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.Service.resetCodeSession: reload: %w", err)
	}
	return refreshed, []LabTaskCompletion{}, nil
}

// resetContainerSession is ResetSession's path for terminal/guided/
// playground/sandbox labs. Staged: the replacement container is started and
// confirmed BEFORE any DB state changes — a start failure here leaves the
// student's existing container, progress, and score completely untouched
// (returns ErrResetFailed; the reset attempt simply didn't consume anything).
// Only once the replacement is healthy does one transaction atomically wipe
// task completions/score and swap the session onto the new container's
// coordinates; the old container is killed only after that swap is durable.
func (s *Service) resetContainerSession(ctx context.Context, session *LabSession, lab *LabDefinition, userID string) (*LabSession, []LabTaskCompletion, error) {
	newResetCount := session.ResetCount + 1

	// Named "mindforge-lab-{sessionID}-{newResetCount}" — distinct from the
	// current container's "-{session.ResetCount}" name, exactly the
	// collision this suffix scheme exists to avoid (docs/labs.md).
	newContainerID, newContainerHost, startErr := s.container.Start(ctx, session.ID, newResetCount, lab.Environment)
	if startErr != nil {
		slog.Error("labs.Service.resetContainerSession: start replacement container", "session_id", session.ID, "error", startErr)
		return nil, nil, ErrResetFailed
	}

	// Same two-step every other provisioning path uses: wait for the image,
	// then apply the lab. A reset that skipped either would hand the student a
	// sandbox subtly unlike the one they started with.
	// Same credential-before-anything-waits ordering as acquireSandbox's
	// cold-start path — a reset's replacement container is a cold start in
	// every respect that matters here (see writeTTYDCredential).
	if credErr := writeContainerCredentials(ctx, s.container, newContainerID, session.ID, s.labJWTSecret); credErr != nil {
		slog.Error("labs.Service.resetContainerSession: write ttyd credential", "session_id", session.ID, "error", credErr)
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, ErrResetFailed
	}
	if _, err := WaitContainerReady(ctx, s.container, newContainerID); err != nil {
		slog.Error("labs.Service.resetContainerSession: replacement never became ready", "session_id", session.ID, "error", err)
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, ErrResetFailed
	}
	if err := s.prepareLabEnvironment(ctx, newContainerID, lab, session); err != nil {
		slog.Error("labs.Service.resetContainerSession: prepare replacement", "session_id", session.ID, "error", err)
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, ErrResetFailed
	}

	if err := s.swapResetContainer(ctx, session, newContainerID, newContainerHost, newResetCount); err != nil {
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, fmt.Errorf("labs.resetContainerSession: %w", err)
	}

	// The new container is authoritative in the DB from this point — only
	// now is it safe to remove the old one.
	if session.ContainerID != nil {
		go s.container.Kill(context.Background(), *session.ContainerID)
	}

	// Fresh container, fresh clone — the same auto-clone hook StartSession
	// runs, so a reset student's repo starter state matches a first-time
	// session's instead of staying permanently empty after their first reset.
	s.runRepoClone(ctx, session, newContainerID)

	refreshed, err := s.repo.GetSession(ctx, session.ID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.Service.resetContainerSession: reload: %w", err)
	}
	return refreshed, []LabTaskCompletion{}, nil
}

// swapResetContainer runs the DB half of a staged reset in one transaction:
// wipe task completions, zero the score, and point the session at the new
// container's coordinates (incrementing reset_count, clearing any pause).
func (s *Service) swapResetContainer(ctx context.Context, session *LabSession, containerID, containerHost string, resetCount int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("labs.Service.swapResetContainer: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := s.repo.ResetTaskCompletions(ctx, tx, session.ID); err != nil {
		return err
	}
	if err := s.repo.ZeroSessionScore(ctx, tx, session.ID); err != nil {
		return err
	}
	if err := s.repo.SwapSessionContainer(ctx, tx, session.ID, containerID, containerHost, resetCount); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("labs.Service.swapResetContainer: commit: %w", err)
	}
	return nil
}

// ─── WaitForReadiness ────────────────────────────────────────────────────────

// ─── VerifyTask ───────────────────────────────────────────────────────────────

// VerifyTask is the public entrypoint for both lab families. It performs the
// checks and bookkeeping shared by every lab type (IDOR/status check, rate
// limit, pinned-snapshot lookup, completion-row upsert, atomic attempt
// increment, lab lookup), then dispatches on lab.LabType to the code-runner
// path (Piston) or the container-exec path (docker exec inside the session's
// already-running container).
func (s *Service) VerifyTask(ctx context.Context, sessionID, taskID, userID, code string) (*VerifyResult, error) {
	// 1. IDOR + status check. Paused is allowed here (not just running): a
	//    container-lab session may be paused when the student comes back to
	//    verify — verifyContainerTask resumes the container before exec'ing
	//    into it. Code labs never reach a paused status today, so this is a
	//    no-op widening for that path.
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}
	// requireSessionLive alone also accepts 'provisioning' (no container/
	// executor ready yet); verification needs one of the two live-and-ready
	// states.
	if session.Status != SessionStatusRunning && session.Status != SessionStatusPaused {
		return nil, ErrSessionNotRunning
	}

	// 2. Rate-limit per (session, task): one attempt every VerifyRateLimitSeconds.
	rateLimitKey := fmt.Sprintf("lab:verify:rate:%s:%s", sessionID, taskID)
	if err := s.acquireCooldown(ctx, rateLimitKey, time.Duration(VerifyRateLimitSeconds)*time.Second, "labs.Service.VerifyTask"); err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}

	// 3. Load the pinned task snapshot for this session.
	tasks, err := s.repo.GetPublishedVersion(ctx, session.TaskVersionID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.VerifyTask: get version: %w", err)
	}
	var task *TaskSnapshot
	for i := range tasks {
		if tasks[i].ID == taskID {
			task = &tasks[i]
			break
		}
	}
	if task == nil {
		return nil, ErrNotFound
	}

	// 4+5. Completion-row upsert + atomic attempt increment (shared with
	// SubmitAll's batch loop).
	attempts, err := s.bumpTaskAttempt(ctx, sessionID, taskID)
	if err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}

	// Load the lab once so both branches can dispatch on lab_type and, on
	// pass, resolve hint penalty / module-completion wiring without a second
	// fetch inside the branch itself.
	lab, err := s.repo.GetLabForSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.VerifyTask: get lab: %w", err)
	}

	if kind, isKind := kindFor(lab); isKind {
		return s.verifyKindTask(ctx, session, lab, kind, tasks, task, attempts)
	}
	if lab.LabType == LabTypeCode {
		if lab.Language == nil {
			return nil, fmt.Errorf("labs.Service.VerifyTask: code lab %s has no language configured", lab.ID)
		}
		return s.verifyCodeTask(ctx, session, lab, tasks, task, code, *lab.Language, attempts)
	}
	return s.verifyContainerTask(ctx, session, lab, tasks, task, attempts)
}

// bumpTaskAttempt ensures a completion row exists for the task (idempotent
// upsert) and atomically increments its attempt counter, returning the new
// attempt count. Shared by the single-task verify path and SubmitAll's batch.
func (s *Service) bumpTaskAttempt(ctx context.Context, sessionID, taskID string) (int, error) {
	if err := s.repo.EnsureTaskCompletion(ctx, sessionID, taskID); err != nil {
		return 0, fmt.Errorf("labs.Service.bumpTaskAttempt: ensure completion: %w", err)
	}
	attempts, err := s.repo.IncrementTaskAttempts(ctx, sessionID, taskID)
	if err != nil {
		return 0, fmt.Errorf("labs.Service.bumpTaskAttempt: increment attempts: %w", err)
	}
	return attempts, nil
}

// verifyCodeTask verifies a code-lab task by running the student's code
// through Piston, executed under the lab's own authoritative language
// (never a client-supplied value — see HandleVerifyTask).
func (s *Service) verifyCodeTask(ctx context.Context, session *LabSession, lab *LabDefinition, tasks []TaskSnapshot, task *TaskSnapshot, code, language string, attempts int) (*VerifyResult, error) {
	// Execute: concatenate student code + verification harness into one file.
	combined := code + "\n\n" + task.VerificationScript
	execCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	passed, stdout, stderr, execErr := s.piston.Execute(execCtx, language, combined)
	if execErr != nil {
		if errors.Is(execErr, ErrExecutorUnavailable) {
			return nil, ErrExecutorUnavailable
		}
		slog.Error("labs.Service.verifyCodeTask: execute", "error", execErr)
		return &VerifyResult{Passed: false, Attempts: attempts, Stderr: execErr.Error()}, nil
	}

	if !passed {
		return &VerifyResult{Passed: false, Attempts: attempts, Stdout: stdout, Stderr: stderr}, nil
	}

	return s.finalizeTaskPass(ctx, session, lab, tasks, task.ID, task.Points, attempts, stdout, stderr)
}

// verifyContainerTask verifies a terminal/guided/playground-lab task by
// running task.VerificationScript inside the session's already-running Docker
// container via `docker exec`. A playground lab has no tasks to verify per
// docs/labs.md, so in practice this path only fires for terminal and guided
// labs; the ContainerID nil-guard below is defense-in-depth for an otherwise
// unreachable state (a running/paused non-code session with no container).
func (s *Service) verifyContainerTask(ctx context.Context, session *LabSession, lab *LabDefinition, tasks []TaskSnapshot, task *TaskSnapshot, attempts int) (*VerifyResult, error) {
	if err := s.ensureContainerResumed(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.Service.verifyContainerTask: %w", err)
	}

	timeoutSec := task.VerifyTimeout()
	// The in-container `timeout` is the real cap; the context deadline is a
	// backstop (exec transport hang) so a verifier can never pin the request.
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec+verifyExecGraceSeconds)*time.Second)
	defer cancel()
	stdout, stderr, exitCode, err := s.container.Exec(execCtx, *session.ContainerID, task.VerificationScript, timeoutSec)
	if err != nil {
		slog.Error("labs.Service.verifyContainerTask: exec", "session", session.ID, "task", task.ID, "error", err)
		return &VerifyResult{Passed: false, Attempts: attempts, Stderr: err.Error()}, nil
	}
	if exitCode != 0 {
		return &VerifyResult{Passed: false, Attempts: attempts, Stdout: stdout, Stderr: stderr}, nil
	}

	return s.finalizeTaskPass(ctx, session, lab, tasks, task.ID, task.Points, attempts, stdout, stderr)
}

// acquireCooldown is the single SetNX rate limit every labs endpoint uses: it
// claims key for window, or returns a *RateLimitedError carrying the key's
// remaining TTL. Fails CLOSED on Redis errors (audit M-13): the cooldown is
// the abuse brake for exec-backed endpoints, so an outage must not remove it.
func (s *Service) acquireCooldown(ctx context.Context, key string, window time.Duration, op string) error {
	set, err := s.rdb.SetNX(ctx, key, 1, window).Result()
	if err != nil {
		slog.Error(op+": rate limit check", "error", err)
		return fmt.Errorf("%s: rate limit check: %w", op, err)
	}
	if set {
		return nil
	}
	ttl, err := s.rdb.PTTL(ctx, key).Result()
	if err != nil || ttl <= 0 {
		ttl = window
	}
	return &RateLimitedError{RetryAfter: ttl}
}

// requireSessionLive is the shared precondition for every session-touching
// endpoint: the session must be non-terminal AND still within its hard
// expires_at deadline. Checking status alone (the previous behavior) left a
// window of up to one minute — the lab.expire_sessions cron interval —
// during which a session past its deadline still looked "running" to every
// request-time check, so verify/exec/terminal traffic kept working well
// past the wall-clock cap docs/labs.md calls HARD. A session found expired
// here is closed out immediately (container killed, status flipped, exactly
// what the reaper would have done) so this and every subsequent request see
// consistent state right away instead of waiting for the next tick.
func (s *Service) requireSessionLive(ctx context.Context, session *LabSession) error {
	if !isNonTerminalStatus(session.Status) {
		return ErrSessionNotRunning
	}
	if time.Now().Before(session.ExpiresAt) {
		// This is the one call site every session-touching endpoint funnels
		// through (verify, file ops, run/submit, ws-token mint, reset) — the
		// natural single place to bump the idle heartbeat. The lab proxy's
		// own 5s WS heartbeat previously was the ONLY writer of
		// last_active_at, so a student editing files in the sandbox IDE with
		// the terminal tab closed, or any code-type lab (no WS at all), read
		// as idle and got paused/reaped mid-work. Best-effort: a failed
		// heartbeat write must never fail the request it's riding along with.
		if err := labheartbeat.Touch(ctx, s.rdb, s.pool, session.ID); err != nil {
			slog.Error("labs.Service.requireSessionLive: update heartbeat", "session_id", session.ID, "error", err)
		}
		return nil
	}
	// Snapshot + kill first (bounded, never blocks the close), then close.
	s.closer.SnapshotAndKill(ctx, session)
	closedAs, err := s.repo.CloseSessionAtDeadline(ctx, session.ID, EndReasonTimeLimit)
	if err != nil {
		slog.Error("labs.Service.requireSessionLive: close at deadline", "session_id", session.ID, "error", err)
	}
	if err := s.repo.RecordSessionContainerUsage(ctx, session.ID); err != nil {
		slog.Error("labs.Service.requireSessionLive: record usage", "session_id", session.ID, "error", err)
	}
	// A CompleteOnFinish session whose required tasks passed closes as
	// 'completed' (repo decides); everything else is 'expired'. The caller
	// gets a distinct error for each so the client can tell them apart.
	if closedAs == SessionStatusCompleted {
		session.Status = SessionStatusCompleted
		return ErrSessionCompletedAtDeadline
	}
	session.Status = SessionStatusExpired
	return ErrSessionExpired
}

// ensureContainerResumed guards every container-touching session operation
// (verify, file read/write/rename/delete, validate, resources) against a
// nil container and a paused container. A paused container can't be exec'd
// into — docker exec would hang against a suspended process tree — so this
// resumes it first, mirroring the same unpause + status-flip the lab proxy
// performs on WS reconnect (docs/labs.md, "Verify on a paused container").
// Mutates session.Status in place on resume so callers see the live value
// without a second fetch.
func (s *Service) ensureContainerResumed(ctx context.Context, session *LabSession) error {
	if session.ContainerID == nil {
		return fmt.Errorf("session %s has no container", session.ID)
	}
	if session.Status == SessionStatusPaused {
		if err := s.container.Unpause(ctx, *session.ContainerID); err != nil {
			return fmt.Errorf("unpause: %w", err)
		}
		// Folds the just-ended pause into the cumulative paused_seconds cost
		// counter and clears paused_at — see migration 011's column comment.
		if err := s.repo.ResumeFromPause(ctx, session.ID); err != nil {
			return fmt.Errorf("update status: %w", err)
		}
		session.Status = SessionStatusRunning
		session.PausedAt = nil
	}
	return nil
}

// finalizeTaskPass is the shared success tail for both verification paths,
// extracted verbatim from the pre-dispatcher VerifyTask body: mark the task
// passed and update the session score inside one transaction, then — guarded
// by a row lock so two concurrent verifies can't both flip the session — check
// whether every non-optional task in the pinned snapshot is now passed and, if
// so, mark the session completed. The embedding course module is completed
// non-fatally outside the transaction (the lab session itself is already
// committed by that point).
func (s *Service) finalizeTaskPass(ctx context.Context, session *LabSession, lab *LabDefinition, tasks []TaskSnapshot, taskID string, points, attempts int, stdout, stderr string) (*VerifyResult, error) {
	completionRows, err := s.repo.GetTaskCompletions(ctx, session.ID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: get completions: %w", err)
	}
	var hintsUsed int
	for _, c := range completionRows {
		if c.TaskID == taskID {
			hintsUsed = c.HintsUsed
			break
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	scoreAdded, err := s.repo.MarkTaskPassed(ctx, tx, session.ID, taskID, points, hintsUsed, lab.HintPenaltyPct)
	if err != nil {
		if errors.Is(err, ErrTaskAlreadyPassed) {
			return &VerifyResult{Passed: true, Attempts: attempts, Stdout: stdout, Stderr: stderr}, nil
		}
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: mark passed: %w", err)
	}

	// Full-completion check: SELECT FOR UPDATE guards against two concurrent verifies
	// both flipping the session to completed.
	var lockedID string
	if err := tx.QueryRow(ctx, "SELECT id FROM lab_sessions WHERE id=$1 FOR UPDATE", session.ID).Scan(&lockedID); err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: lock session: %w", err)
	}

	nonOptionalIDs := make([]string, 0, len(tasks))
	for _, t := range tasks {
		if !t.IsOptional {
			nonOptionalIDs = append(nonOptionalIDs, t.ID)
		}
	}
	// Query via tx, not s.pool: this must see the MarkTaskPassed row just
	// written above in this same uncommitted transaction, which a separate
	// pool connection would not observe yet.
	passedCount, err := s.repo.CountPassedNonOptionalTasks(ctx, tx, session.ID, nonOptionalIDs)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: count passed: %w", err)
	}

	requiredPassed := len(nonOptionalIDs) > 0 && passedCount >= len(nonOptionalIDs)
	// Completion policy: most labs complete the instant the last required
	// task passes; CompleteOnFinish kinds only record it (the session stays
	// active for the optional write-up until Finish/deadline) but the course
	// module is still credited now so progress and unlocks aren't delayed.
	sessionCompleted := requiredPassed && s.completionPolicy(lab) == labkinds.CompleteOnRequiredPass
	creditModule := sessionCompleted
	if requiredPassed && !sessionCompleted {
		first, err := s.repo.MarkRequiredPassed(ctx, tx, session.ID)
		if err != nil {
			return nil, fmt.Errorf("labs.Service.finalizeTaskPass: %w", err)
		}
		creditModule = first
	}
	if sessionCompleted {
		// UpdateSessionCompleted no longer takes a score to write — it
		// RETURNs the row's current value instead. MarkTaskPassed above
		// already did `score = score + scoreAdded` atomically in this same
		// transaction; writing session.Score+scoreAdded here (the caller's
		// in-memory snapshot, taken whenever the request started) used to
		// silently clobber whatever a concurrent verify for a different task
		// had just added, since the FOR UPDATE lock above is taken AFTER
		// MarkTaskPassed's write, not before it.
		if _, err := s.repo.UpdateSessionCompleted(ctx, tx, session.ID); err != nil {
			return nil, fmt.Errorf("labs.Service.finalizeTaskPass: complete session: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: commit: %w", err)
	}

	if sessionCompleted {
		if err := s.repo.RecordSessionContainerUsage(ctx, session.ID); err != nil {
			slog.Error("labs.Service.finalizeTaskPass: record usage", "session_id", session.ID, "error", err)
		}
	}

	// Complete the placement module this session was actually launched from
	// (non-fatal: the lab session itself is already committed above).
	// session.ModuleID — set at StartSession from the course_modules row the
	// student clicked "Launch Lab" on — is authoritative: it's what makes one
	// published lab placed in two different courses complete the right
	// module in each, instead of always completing lab.ModuleID (the single
	// legacy module_id column on lab_definitions itself). A session with no
	// ModuleID (library "try", or a pre-migration session still in flight)
	// falls back to the lab's own legacy module_id/course_id when present;
	// standalone labs with neither are skipped — there is no module to
	// complete.
	if creditModule && s.coursesSvc != nil {
		// A placement's course is the module's own course, not the lab's
		// authoring course — a library-placed lab lives in a different one.
		moduleID, courseID := session.ModuleID, lab.CourseID
		if moduleID == nil {
			moduleID = lab.ModuleID
		} else if placedCourseID, err := s.repo.GetModuleCourseID(ctx, *moduleID); err != nil {
			slog.Error("labs.Service.finalizeTaskPass: resolve placement course", "session", session.ID, "module", *moduleID, "err", err)
			courseID = nil
		} else {
			courseID = &placedCourseID
		}
		if moduleID != nil && courseID != nil {
			if _, _, err := s.coursesSvc.CompleteModule(ctx, session.UserID, session.OrgID, *moduleID, *courseID); err != nil {
				slog.Error("labs.Service.finalizeTaskPass: complete embedding module", "session", session.ID, "module", *moduleID, "err", err)
			}
		}
	}

	return &VerifyResult{
		Passed:           true,
		Attempts:         attempts,
		ScoreAdded:       scoreAdded,
		Stdout:           stdout,
		SessionCompleted: sessionCompleted,
	}, nil
}

// ─── WaitForReadiness ────────────────────────────────────────────────────────

// waitForReadinessDeadline hard-bounds one SSE connection. Provisioning
// itself is bounded by ProvisionTimeoutSeconds and the stuck-provisioning
// reaper by that plus ProvisionReapGraceSeconds — this adds its own margin on
// top so a client that's still connected genuinely gets an answer (or a
// clean disconnect) rather than the handler goroutine running forever on a
// status this loop never learns has gone terminal.
const waitForReadinessDeadline = time.Duration(ProvisionTimeoutSeconds+ProvisionReapGraceSeconds+30) * time.Second

// WaitForReadiness streams Server-Sent Events until the session leaves
// 'provisioning' — for any reason. It subscribes to a Redis channel
// published by the provisioning goroutine and polls the DB every 2 s as a
// fallback in case the pub/sub message was missed. Terminating only on
// 'running' or 'failed' (the previous behavior) left every OTHER terminal
// status — 'completed'/'expired'/'terminated_abuse', reachable if a session
// is reaped or ended while still being waited on — stuck polling the DB and
// holding a Redis subscription open for as long as the client stayed
// connected; waitForReadinessDeadline below is the hard backstop for that
// same reason. Every non-'running' terminal status reports "failed" to the
// client: the wire protocol (and every current frontend listener) only
// distinguishes ready/failed, and "session ended without ever becoming
// ready" is accurately a failure to become ready from the waiting client's
// point of view.
func (s *Service) WaitForReadiness(ctx context.Context, w http.ResponseWriter, sessionID string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httputil.WriteError(w, http.StatusInternalServerError, "Streaming unsupported.")
		return
	}

	ctx, cancel := context.WithTimeout(ctx, waitForReadinessDeadline)
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	emit := func(eventType string) {
		fmt.Fprintf(w, "data: {\"type\":%q}\n\n", eventType)
		flusher.Flush()
	}
	// terminalEvent reports the SSE event for a session status, and whether
	// the wait is over. Non-terminal ('provisioning') keeps the loop going.
	terminalEvent := func(status string) (event string, done bool) {
		switch status {
		case SessionStatusRunning:
			return "ready", true
		case SessionStatusProvisioning:
			return "", false
		default:
			return "failed", true
		}
	}

	// Fast path: session may already be terminal before we even subscribe.
	if session, err := s.repo.GetSessionByID(ctx, sessionID); err == nil {
		if event, done := terminalEvent(session.Status); done {
			emit(event)
			return
		}
	}

	pubsub := s.rdb.Subscribe(ctx, "lab:events:"+sessionID)
	defer pubsub.Close()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-pubsub.Channel():
			if !ok {
				return
			}
			switch msg.Payload {
			case "ready":
				emit("ready")
				return
			case "failed":
				emit("failed")
				return
			}
		case <-ticker.C:
			session, err := s.repo.GetSessionByID(ctx, sessionID)
			if err != nil {
				slog.Error("labs.Service.WaitForReadiness: poll session", "session_id", sessionID, "error", err)
				return
			}
			if event, done := terminalEvent(session.Status); done {
				emit(event)
				return
			}
		}
	}
}

// imageAllowed applies the org's image allowlist. An image whose
// ImageProfile.RequiresOrgAllowlist is true (see ContainerRuntime.Classify —
// nested-Docker images today) is never a platform default — it requires an
// explicit allowed_images entry regardless of how large that list otherwise
// is. For an ordinary image, an empty allowed_images list means "no
// restriction"; a non-empty list restricts to it.
func (s *Service) imageAllowed(orgCfg LabOrgConfig, image string) bool {
	if s.container.Classify(image).RequiresOrgAllowlist {
		return slices.Contains(orgCfg.AllowedImages, image)
	}
	return len(orgCfg.AllowedImages) == 0 || slices.Contains(orgCfg.AllowedImages, image)
}

// CheckImageAllowed returns ErrImageNotAllowed when orgID's allowlist would
// refuse to start a session on image, so placing such a lab in a course fails
// up front instead of at a student's first launch.
func (s *Service) CheckImageAllowed(ctx context.Context, orgID, image string) error {
	orgCfg, err := s.repo.GetOrgConfig(ctx, orgID)
	if err != nil {
		return fmt.Errorf("labs.Service.CheckImageAllowed: get org config: %w", err)
	}
	if !s.imageAllowed(orgCfg, image) {
		return ErrImageNotAllowed
	}
	return nil
}
