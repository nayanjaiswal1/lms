package labs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/ratelimit"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/mindforge/backend/internal/courses"
	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/labheartbeat"
	"github.com/mindforge/backend/internal/labimages"
	"github.com/mindforge/backend/internal/labkinds"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/pricing"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/storage"
	"github.com/redis/go-redis/v9"
)

type VerifyResult struct {
	Passed           bool   `json:"passed"`
	Attempts         int    `json:"attempts"`
	ScoreAdded       int    `json:"score_added"`
	Stdout           string `json:"stdout,omitempty"`
	Stderr           string `json:"stderr,omitempty"`
	SessionCompleted bool   `json:"session_completed"`
}

type RepoPreparer interface {
	PrepareLabRepo(ctx context.Context, sessionID, userID, labID string) (script string, err error)
}

type Service struct {
	repo      *Repo
	container ContainerRuntime

	closer        *SandboxCloser
	rdb           *redis.Client
	pool          *pgxpool.Pool
	piston        *labPiston
	coursesSvc    *courses.Service
	repoPreparer  RepoPreparer
	notifications *notifications.Service
	entitlements  *ent.Service

	labJWTSecret string

	snippetLimiter    *ratelimit.Limiter
	snippetDailyLimit int

	freePoolMax int

	aiProvider llm.LLMProvider

	bundleStore storage.PrivateStore

	gradeTimeout time.Duration
}

func NewService(repo *Repo, container ContainerRuntime, rdb *redis.Client, pool *pgxpool.Pool, piston *labPiston, coursesSvc *courses.Service, repoPreparer RepoPreparer, notifSvc *notifications.Service, entitlementsSvc *ent.Service, jwtSecret string, aiProvider llm.LLMProvider, bundleStore storage.PrivateStore) *Service {
	return &Service{repo: repo, container: container, closer: NewSandboxCloser(repo, container), rdb: rdb, pool: pool, piston: piston, coursesSvc: coursesSvc, repoPreparer: repoPreparer, notifications: notifSvc, entitlements: entitlementsSvc, labJWTSecret: jwtSecret, snippetLimiter: ratelimit.New(rdb), snippetDailyLimit: DefaultSnippetDailyLimit, aiProvider: aiProvider, bundleStore: bundleStore}
}

const WSTokenType = "lab_ws"

const WSTokenKeyPrefix = "lab:wstoken:"

type wsTokenClaims struct {
	SessionID string `json:"session_id"`
	UserID    string `json:"user_id"`
	Type      string `json:"typ"`
	jwt.RegisteredClaims
}

func (s *Service) StartSession(ctx context.Context, labID, userID, orgID string, isTest bool, idempotencyKey string, moduleID *string) (*LabSession, error) {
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

	if !lab.IsPublished || lab.PublishedVersionID == nil {
		return nil, ErrLabNotPublished
	}

	lab, err = s.repo.WithVersionConfig(ctx, s.pool, lab, *lab.PublishedVersionID)
	if err != nil {
		return nil, fmt.Errorf("labs.StartSession: %w", err)
	}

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

			if delErr := s.rdb.Del(ctx, idemKey).Err(); delErr != nil {
				slog.Warn("labs.Service.StartSession: clear stale idempotency key", "error", delErr)
			}
		}
	}

	orgCfg, err := s.repo.GetOrgConfig(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: get org config: %w", err)
	}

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

	var variantKey *string
	if _, isKind := kindFor(lab); isKind {
		vk, err := s.choosePinnedVariant(ctx, lab, userID)
		if err != nil {
			return nil, fmt.Errorf("labs.StartSession: %w", err)
		}
		variantKey = &vk
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1)::bigint)", orgID); err != nil {
		return nil, fmt.Errorf("labs.Service.StartSession: advisory lock: %w", err)
	}

	versionID, releaseID, lab, err := s.pinStart(ctx, tx, lab)
	if err != nil {
		return nil, fmt.Errorf("labs.StartSession: %w", err)
	}
	if !s.imageAllowed(orgCfg, lab.Environment) {
		return nil, ErrImageNotAllowed
	}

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
			if _, err := s.pool.Exec(ctx,
				`INSERT INTO lab_capacity_rejections (user_id, org_id) VALUES ($1, $2)`, userID, orgID,
			); err != nil {
				slog.Warn("labs.Service.StartSession: record capacity rejection", "error", err)
			}
			return nil, ErrFreePoolFull
		}
	}

	sessionMinutes := min(lab.MaxDuration, orgCfg.MaxSessionDuration, MaxSessionDurationCap)
	now := time.Now()
	expiresAt := now.Add(time.Duration(sessionMinutes) * time.Minute)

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

	if idempotencyKey != "" {
		if err := s.rdb.Set(ctx, idemKey, session.ID, 10*time.Minute).Err(); err != nil {
			slog.Error("labs.Service.StartSession: store idempotency key", "error", err)
		}
	}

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

func (s *Service) provisionContainer(ctx context.Context, session *LabSession, lab *LabDefinition) {
	release, held := s.holdProvision(ctx, session.ID)
	if !held {
		return
	}
	defer release()
	provisionCtx, cancel := context.WithTimeout(ctx, ProvisionTimeoutSeconds*time.Second)
	defer cancel()
	steps := &startSteps{last: time.Now()}

	fail := func(stage string, err error) {
		slog.Error("labs.Service.provisionContainer: "+stage, "session_id", session.ID, "error", err)
		endReason, errText := provisionFailure(err)
		if updateErr := s.repo.UpdateSessionFailed(ctx, session.ID, endReason, &errText); updateErr != nil {
			if errors.Is(updateErr, ErrSessionTerminal) {
				return
			}
			slog.Error("labs.Service.provisionContainer: mark failed", "session_id", session.ID, "error", updateErr)
		}

		if endReason == EndReasonProvisionFailed {
			s.notifyRepeatedProvisionFailures(context.Background(), session.LabID, session.OrgID)
		}
		if pubErr := s.rdb.Publish(ctx, "lab:events:"+session.ID, "failed").Err(); pubErr != nil {
			slog.Error("labs.Service.provisionContainer: publish failed", "session_id", session.ID, "error", pubErr)
		}
	}

	workspace, err := s.kindWorkspace(provisionCtx, lab, session)
	if err != nil {
		fail("load lab files", err)
		return
	}
	steps.done("files")

	containerID, containerHost, err := s.acquireSandbox(provisionCtx, session, lab, steps)
	if err != nil {
		fail("acquire sandbox", err)
		return
	}

	if err := s.prepareLabEnvironment(provisionCtx, containerID, lab, session, workspace); err != nil {
		_ = s.container.Kill(context.Background(), containerID)
		fail("prepare lab environment", err)
		return
	}
	steps.done("setup")

	if err := s.repo.UpdateSessionRunning(ctx, session.ID, containerID, containerHost); err != nil {
		if errors.Is(err, ErrSessionTerminal) {
			if killErr := s.container.Kill(context.Background(), containerID); killErr != nil {
				slog.Error("labs.Service.provisionContainer: kill sandbox of ended session", "session_id", session.ID, "error", killErr)
			}
			return
		}
		slog.Error("labs.Service.provisionContainer: update running", "session_id", session.ID, "error", err)
	}
	slog.Info(startStepsMessage, append([]any{"lab_type", lab.LabType, "image", lab.Environment}, steps.attrs...)...)
	s.runRepoClone(ctx, session, containerID)
	if err := s.rdb.Publish(ctx, "lab:events:"+session.ID, "ready").Err(); err != nil {
		slog.Error("labs.Service.provisionContainer: publish ready", "session_id", session.ID, "error", err)
	}
}

const startStepsMessage = "labs: sandbox started"

type startSteps struct {
	last  time.Time
	attrs []any
}

func (t *startSteps) done(step string) {
	now := time.Now()
	t.attrs = append(t.attrs, step+"_ms", now.Sub(t.last).Milliseconds())
	t.last = now
}

func provisionFailure(err error) (endReason, detail string) {
	if errors.Is(err, ErrUnschedulable) {
		return EndReasonNoCapacity, NoCapacityMessage
	}
	if errors.Is(err, storage.ErrObjectNotFound) || errors.Is(err, ErrBundleCorrupt) {
		return EndReasonProvisionFailed, LabFilesMissingMessage
	}
	return EndReasonProvisionFailed, ProvisionFailedMessage
}

func (s *Service) acquireSandbox(ctx context.Context, session *LabSession, lab *LabDefinition, steps *startSteps) (containerID, containerHost string, err error) {
	if session.ResetCount == 0 && !s.container.Classify(lab.Environment).SkipPreWarm {
		warm, claimErr := s.repo.ClaimWarmContainer(ctx, lab.Environment, session.ID)
		if claimErr != nil {
			slog.Error("labs.Service.acquireSandbox: claim warm", "session_id", session.ID, "error", claimErr)
		} else if warm != nil {
			if s.container.IsRunning(ctx, warm.ContainerID) && ProbeContainerReady(ctx, s.container, warm.ContainerID) {
				if credErr := writeContainerCredentials(ctx, s.container, warm.ContainerID, session.ID, s.labJWTSecret); credErr != nil {
					slog.Error("labs.Service.acquireSandbox: write ttyd credential on claimed warm container, cold-starting",
						"session_id", session.ID, "warm_id", warm.ID, "error", credErr)
					if delErr := s.repo.DeleteWarmContainer(ctx, warm.ID); delErr != nil {
						slog.Error("labs.Service.acquireSandbox: delete dead warm row", "warm_id", warm.ID, "error", delErr)
					}
					_ = s.container.Kill(ctx, warm.ContainerID)
				} else {
					steps.done("warm_claim")
					return warm.ContainerID, warm.ContainerHost, nil
				}
			} else {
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
	steps.done("pod")

	if credErr := writeContainerCredentials(ctx, s.container, containerID, session.ID, s.labJWTSecret); credErr != nil {
		_ = s.container.Kill(context.Background(), containerID)
		return "", "", fmt.Errorf("labs.Service.acquireSandbox: write ttyd credential: %w", credErr)
	}
	steps.done("credentials")
	if _, err := WaitContainerReady(ctx, s.container, containerID); err != nil {
		_ = s.container.Kill(context.Background(), containerID)
		return "", "", fmt.Errorf("labs.Service.acquireSandbox: %w", err)
	}
	steps.done("services")
	return containerID, containerHost, nil
}

func (s *Service) kindWorkspace(ctx context.Context, lab *LabDefinition, session *LabSession) ([]byte, error) {
	if _, isKind := kindFor(lab); !isKind {
		return nil, nil
	}
	v, err := s.sessionVariant(ctx, lab, session, true, false)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.kindWorkspace: %w", err)
	}
	return v.WorkspaceBundle, nil
}

func (s *Service) prepareLabEnvironment(ctx context.Context, containerID string, lab *LabDefinition, session *LabSession, workspace []byte) error {
	if _, isKind := kindFor(lab); isKind {
		if err := s.seedKindWorkspace(ctx, containerID, workspace, session); err != nil {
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

	lab, err := s.repo.GetLabForPlacement(ctx, labID, orgID)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: get lab", "lab_id", labID, "error", err)
		return
	}

	recipients, err := s.repo.OrgOwnersAndAdmins(ctx, lab.OrgID)
	if err != nil {
		slog.Error("labs.Service.notifyRepeatedProvisionFailures: get recipients", "org_id", lab.OrgID, "error", err)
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
		OrgID:      lab.OrgID,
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

const repoCloneTimeoutSec = 45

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

func (s *Service) ListActiveSessions(ctx context.Context, userID string) ([]ActiveLabSession, error) {
	sessions, err := s.repo.ListActiveSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.ListActiveSessions: %w", err)
	}
	return sessions, nil
}

func (s *Service) MintWSToken(ctx context.Context, sessionID, userID, jwtSecret, jwtIssuer string) (string, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return "", fmt.Errorf("labs.MintWSToken: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return "", fmt.Errorf("labs.MintWSToken: %w", err)
	}

	if session.Status == SessionStatusPaused {
		if err := s.ensureContainerResumed(ctx, session); err != nil {
			return "", fmt.Errorf("labs.Service.MintWSToken: resume: %w", err)
		}
	}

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

	if err := s.rdb.Set(ctx, WSTokenKeyPrefix+authtoken.Hash(tokenStr), sessionID, 5*time.Minute).Err(); err != nil {
		return "", fmt.Errorf("labs.Service.MintWSToken: register token: %w", err)
	}

	return tokenStr, nil
}

func (s *Service) EndSession(ctx context.Context, sessionID, userID string) error {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.EndSession: %w", err)
	}
	if !isNonTerminalStatus(session.Status) {
		return ErrSessionTerminal
	}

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

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("labs.Service.EndSession: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	lockedStatus, err := s.repo.LockSessionStatus(ctx, tx, sessionID)
	if err != nil {
		return fmt.Errorf("labs.Service.EndSession: %w", err)
	}
	if !isNonTerminalStatus(lockedStatus) {
		return ErrSessionTerminal
	}
	session.Status = lockedStatus

	passedCount, err := s.repo.CountPassedNonOptionalTasks(ctx, tx, sessionID, nonOptionalIDs)
	if err != nil {
		return fmt.Errorf("labs.Service.EndSession: count passed: %w", err)
	}
	completed := len(nonOptionalIDs) == 0 || passedCount >= len(nonOptionalIDs)

	if completed {
		if _, err := s.repo.UpdateSessionCompleted(ctx, tx, sessionID, EndReasonUserEnded); err != nil {
			return fmt.Errorf("labs.Service.EndSession: update completed: %w", err)
		}
	} else if err := s.repo.EndSessionEarly(ctx, tx, sessionID); err != nil {
		return fmt.Errorf("labs.Service.EndSession: update expired: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("labs.Service.EndSession: commit: %w", err)
	}

	if err := s.repo.RecordSessionContainerUsage(ctx, sessionID); err != nil {
		slog.Error("labs.Service.EndSession: record usage", "session_id", sessionID, "error", err)
	}

	if completed {
		s.closer.Snapshot(ctx, session)
	}
	if session.ContainerID != nil {
		go s.container.Kill(context.Background(), *session.ContainerID)
	}

	return nil
}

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

func (s *Service) resetContainerSession(ctx context.Context, session *LabSession, lab *LabDefinition, userID string) (*LabSession, []LabTaskCompletion, error) {
	newResetCount := session.ResetCount + 1

	newContainerID, newContainerHost, startErr := s.container.Start(ctx, session.ID, newResetCount, lab.Environment)
	if startErr != nil {
		slog.Error("labs.Service.resetContainerSession: start replacement container", "session_id", session.ID, "error", startErr)
		return nil, nil, ErrResetFailed
	}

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
	workspace, err := s.kindWorkspace(ctx, lab, session)
	if err != nil {
		slog.Error("labs.Service.resetContainerSession: load lab files", "session_id", session.ID, "error", err)
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, ErrResetFailed
	}
	if err := s.prepareLabEnvironment(ctx, newContainerID, lab, session, workspace); err != nil {
		slog.Error("labs.Service.resetContainerSession: prepare replacement", "session_id", session.ID, "error", err)
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, ErrResetFailed
	}

	if err := s.swapResetContainer(ctx, session, newContainerID, newContainerHost, newResetCount); err != nil {
		_ = s.container.Kill(context.Background(), newContainerID)
		return nil, nil, fmt.Errorf("labs.resetContainerSession: %w", err)
	}

	if session.ContainerID != nil {
		go s.container.Kill(context.Background(), *session.ContainerID)
	}

	s.runRepoClone(ctx, session, newContainerID)

	refreshed, err := s.repo.GetSession(ctx, session.ID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("labs.Service.resetContainerSession: reload: %w", err)
	}
	return refreshed, []LabTaskCompletion{}, nil
}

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

func (s *Service) VerifyTask(ctx context.Context, sessionID, taskID, userID, code string) (*VerifyResult, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}

	if session.Status != SessionStatusRunning && session.Status != SessionStatusPaused {
		return nil, ErrSessionNotRunning
	}

	rateLimitKey := fmt.Sprintf("lab:verify:rate:%s:%s", sessionID, taskID)
	if err := s.acquireCooldown(ctx, rateLimitKey, time.Duration(VerifyRateLimitSeconds)*time.Second, "labs.Service.VerifyTask"); err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}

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

	attempts, err := s.bumpTaskAttempt(ctx, sessionID, taskID)
	if err != nil {
		return nil, fmt.Errorf("labs.VerifyTask: %w", err)
	}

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

func (s *Service) verifyCodeTask(ctx context.Context, session *LabSession, lab *LabDefinition, tasks []TaskSnapshot, task *TaskSnapshot, code, language string, attempts int) (*VerifyResult, error) {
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

func (s *Service) verifyContainerTask(ctx context.Context, session *LabSession, lab *LabDefinition, tasks []TaskSnapshot, task *TaskSnapshot, attempts int) (*VerifyResult, error) {
	if err := s.ensureContainerResumed(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.Service.verifyContainerTask: %w", err)
	}

	timeoutSec := task.VerifyTimeout()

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

func (s *Service) requireSessionLive(ctx context.Context, session *LabSession) error {
	if !isNonTerminalStatus(session.Status) {
		return ErrSessionNotRunning
	}
	if time.Now().Before(session.ExpiresAt) {
		if err := labheartbeat.Touch(ctx, s.rdb, s.pool, session.ID); err != nil {
			slog.Error("labs.Service.requireSessionLive: update heartbeat", "session_id", session.ID, "error", err)
		}
		return nil
	}

	s.closer.SnapshotAndKill(ctx, session)
	closedAs, err := s.repo.CloseSessionAtDeadline(ctx, session.ID, EndReasonTimeLimit)
	if err != nil {
		slog.Error("labs.Service.requireSessionLive: close at deadline", "session_id", session.ID, "error", err)
	}
	if err := s.repo.RecordSessionContainerUsage(ctx, session.ID); err != nil {
		slog.Error("labs.Service.requireSessionLive: record usage", "session_id", session.ID, "error", err)
	}

	if closedAs == SessionStatusCompleted {
		session.Status = SessionStatusCompleted
		return ErrSessionCompletedAtDeadline
	}
	session.Status = SessionStatusExpired
	return ErrSessionExpired
}

func (s *Service) ensureContainerResumed(ctx context.Context, session *LabSession) error {
	if session.ContainerID == nil {
		return fmt.Errorf("session %s has no container", session.ID)
	}
	if session.Status == SessionStatusPaused {
		if err := s.container.Unpause(ctx, *session.ContainerID); err != nil {
			return fmt.Errorf("unpause: %w", err)
		}

		if err := s.repo.ResumeFromPause(ctx, session.ID); err != nil {
			return fmt.Errorf("update status: %w", err)
		}
		session.Status = SessionStatusRunning
		session.PausedAt = nil
	}
	return nil
}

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

	lockedStatus, err := s.repo.LockSessionStatus(ctx, tx, session.ID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: %w", err)
	}
	if !isNonTerminalStatus(lockedStatus) {
		return nil, ErrSessionTerminal
	}

	nonOptionalIDs := make([]string, 0, len(tasks))
	for _, t := range tasks {
		if !t.IsOptional {
			nonOptionalIDs = append(nonOptionalIDs, t.ID)
		}
	}

	passedCount, err := s.repo.CountPassedNonOptionalTasks(ctx, tx, session.ID, nonOptionalIDs)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.finalizeTaskPass: count passed: %w", err)
	}

	requiredPassed := len(nonOptionalIDs) > 0 && passedCount >= len(nonOptionalIDs)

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
		if _, err := s.repo.UpdateSessionCompleted(ctx, tx, session.ID, ""); err != nil {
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

	if creditModule && s.coursesSvc != nil {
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

const waitForReadinessDeadline = time.Duration(ProvisionTimeoutSeconds+ProvisionReapGraceSeconds+30) * time.Second

type readinessEvent struct {
	Type    string `json:"type"`
	Message string `json:"message,omitempty"`
}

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
		event := readinessEvent{Type: eventType}
		if eventType == "failed" {
			event.Message = ProvisionFailedMessage
			if session, err := s.repo.GetSessionByID(context.WithoutCancel(ctx), sessionID); err == nil && session.ProvisionError != nil {
				event.Message = *session.ProvisionError
			}
		}
		data, err := json.Marshal(event)
		if err != nil {
			slog.Error("labs.Service.WaitForReadiness: marshal event", "session_id", sessionID, "error", err)
			return
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			slog.Debug("labs.Service.WaitForReadiness: client gone", "session_id", sessionID, "error", err)
			return
		}
		flusher.Flush()
	}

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

func (s *Service) imageAllowed(orgCfg LabOrgConfig, image string) bool {
	if s.container.Classify(image).RequiresOrgAllowlist {
		return slices.Contains(orgCfg.AllowedImages, image)
	}
	return len(orgCfg.AllowedImages) == 0 || slices.Contains(orgCfg.AllowedImages, image)
}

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
