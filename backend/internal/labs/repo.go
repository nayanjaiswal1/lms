package labs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
)

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

func (r *Repo) GetLab(ctx context.Context, labID, orgID string) (*LabDefinition, error) {
	var l LabDefinition
	err := r.pool.QueryRow(ctx, `
		SELECT id, org_id, course_id, module_id, scope, title, description, lab_type, environment, preview_port,
		       language, setup_script, run_script, max_duration, max_resets, hint_penalty_pct, is_required, is_published,
		       published_version_id, workspace_layout, created_by, created_at, updated_at, library_visibility, build_id
		FROM lab_definitions WHERE id=$1 AND org_id=$2`,
		labID, orgID,
	).Scan(
		&l.ID, &l.OrgID, &l.CourseID, &l.ModuleID, &l.Scope, &l.Title, &l.Description,
		&l.LabType, &l.Environment, &l.PreviewPort, &l.Language, &l.SetupScript, &l.RunScript, &l.MaxDuration, &l.MaxResets,
		&l.HintPenaltyPct, &l.IsRequired, &l.IsPublished, &l.PublishedVersionID, &l.WorkspaceLayout,
		&l.CreatedBy, &l.CreatedAt, &l.UpdatedAt, &l.LibraryVisibility, &l.BuildID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetLab: %w", err)
	}
	return &l, nil
}

func (r *Repo) GetLabForPlacement(ctx context.Context, labID, orgID string) (*LabDefinition, error) {
	return r.getLabForPlacement(ctx, r.pool, labID, orgID)
}

func (r *Repo) GetLabForPlacementTx(ctx context.Context, tx pgx.Tx, labID, orgID string) (*LabDefinition, error) {
	return r.getLabForPlacement(ctx, tx, labID, orgID)
}

func (r *Repo) getLabForPlacement(ctx context.Context, q rowQuerier, labID, orgID string) (*LabDefinition, error) {
	var l LabDefinition
	err := q.QueryRow(ctx, `
		SELECT id, org_id, course_id, module_id, scope, title, description, lab_type, environment, preview_port,
		       language, setup_script, run_script, max_duration, max_resets, hint_penalty_pct, is_required, is_published,
		       published_version_id, workspace_layout, created_by, created_at, updated_at, library_visibility, build_id
		FROM lab_definitions WHERE id=$1 AND (org_id=$2 OR library_visibility='platform')`,
		labID, orgID,
	).Scan(
		&l.ID, &l.OrgID, &l.CourseID, &l.ModuleID, &l.Scope, &l.Title, &l.Description,
		&l.LabType, &l.Environment, &l.PreviewPort, &l.Language, &l.SetupScript, &l.RunScript, &l.MaxDuration, &l.MaxResets,
		&l.HintPenaltyPct, &l.IsRequired, &l.IsPublished, &l.PublishedVersionID, &l.WorkspaceLayout,
		&l.CreatedBy, &l.CreatedAt, &l.UpdatedAt, &l.LibraryVisibility, &l.BuildID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetLabForPlacement: %w", err)
	}
	return &l, nil
}

func (r *Repo) GetLabByModuleID(ctx context.Context, moduleID, orgID string) (*LabDefinition, error) {
	var l LabDefinition
	err := r.pool.QueryRow(ctx, `
		SELECT l.id, l.org_id, l.course_id, l.module_id, l.scope, l.title, l.description, l.lab_type, l.environment,
		       l.preview_port, l.language, l.setup_script, l.run_script, l.max_duration, l.max_resets, l.hint_penalty_pct,
		       cm.lab_is_required, l.is_published, l.published_version_id, l.workspace_layout, l.created_by,
		       l.created_at, l.updated_at, l.library_visibility, l.build_id
		FROM course_modules cm
		JOIN courses c ON c.id = cm.course_id
		JOIN lab_definitions l ON l.id = cm.lab_id
		WHERE cm.id=$1 AND cm.deleted_at IS NULL AND c.org_id=$2
		  AND (l.org_id=$2 OR l.library_visibility='platform') AND l.is_published=true
		LIMIT 1`,
		moduleID, orgID,
	).Scan(
		&l.ID, &l.OrgID, &l.CourseID, &l.ModuleID, &l.Scope, &l.Title, &l.Description,
		&l.LabType, &l.Environment, &l.PreviewPort, &l.Language, &l.SetupScript, &l.RunScript, &l.MaxDuration, &l.MaxResets,
		&l.HintPenaltyPct, &l.IsRequired, &l.IsPublished, &l.PublishedVersionID, &l.WorkspaceLayout,
		&l.CreatedBy, &l.CreatedAt, &l.UpdatedAt, &l.LibraryVisibility, &l.BuildID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetLabByModuleID: %w", err)
	}
	return &l, nil
}

func (r *Repo) WithVersionConfig(ctx context.Context, q rowQuerier, lab *LabDefinition, versionID string) (*LabDefinition, error) {
	out := *lab
	err := q.QueryRow(ctx, `
		SELECT environment, setup_script, run_script, max_duration, max_resets, preview_port, hint_penalty_pct, workspace_layout
		FROM lab_task_versions WHERE id=$1 AND lab_id=$2`, versionID, lab.ID,
	).Scan(&out.Environment, &out.SetupScript, &out.RunScript, &out.MaxDuration, &out.MaxResets,
		&out.PreviewPort, &out.HintPenaltyPct, &out.WorkspaceLayout)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.WithVersionConfig: %w", err)
	}
	return &out, nil
}

func (r *Repo) GetLabForSession(ctx context.Context, session *LabSession) (*LabDefinition, error) {
	lab, err := r.getLabForPlacement(ctx, r.pool, session.LabID, session.OrgID)
	if err != nil {
		return nil, err
	}
	return r.WithVersionConfig(ctx, r.pool, lab, session.TaskVersionID)
}

func (r *Repo) TaskVersionBelongsToLab(ctx context.Context, versionID, labID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM lab_task_versions WHERE id=$1 AND lab_id=$2)`,
		versionID, labID,
	).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("labs.Repo.TaskVersionBelongsToLab: %w", err)
	}
	return ok, nil
}

func (r *Repo) GetPublishedVersion(ctx context.Context, versionID string) ([]TaskSnapshot, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, position, title, description, verification_script,
		        COALESCE(hint_context, ''), COALESCE(explanation_context, ''),
		        points, is_optional, is_stateful, COALESCE(verify_timeout_seconds, 0), grader
		 FROM lab_task_version_items WHERE task_version_id=$1 ORDER BY position`,
		versionID,
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.GetPublishedVersion: %w", err)
	}
	defer rows.Close()
	tasks := make([]TaskSnapshot, 0)
	for rows.Next() {
		var t TaskSnapshot
		if err := rows.Scan(&t.ID, &t.Position, &t.Title, &t.Description, &t.VerificationScript,
			&t.HintContext, &t.ExplanationContext, &t.Points, &t.IsOptional, &t.IsStateful, &t.VerifyTimeoutSeconds, &t.Grader); err != nil {
			return nil, fmt.Errorf("labs.Repo.GetPublishedVersion: scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("labs.Repo.GetPublishedVersion: rows: %w", err)
	}

	return tasks, nil
}

func (r *Repo) GetOrgConfig(ctx context.Context, orgID string) (LabOrgConfig, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(labs, '{}'::jsonb) FROM org_settings WHERE org_id=$1`,
		orgID,
	).Scan(&raw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LabOrgConfig{
				OrgID:                 orgID,
				MaxConcurrentSessions: MaxConcurrentSessionsDefault,
				MaxSessionDuration:    MaxSessionDurationDefault,
				DebugUI:               DebugUIOld,
			}, nil
		}
		return LabOrgConfig{}, fmt.Errorf("labs.Repo.GetOrgConfig: %w", err)
	}

	cfg := LabOrgConfig{
		OrgID:                 orgID,
		MaxConcurrentSessions: MaxConcurrentSessionsDefault,
		MaxSessionDuration:    MaxSessionDurationDefault,
		DebugUI:               DebugUIOld,
	}

	type labsJSON struct {
		MaxConcurrentSessions *int     `json:"max_concurrent_sessions"`
		MaxSessionDuration    *int     `json:"max_session_duration"`
		AllowedImages         []string `json:"allowed_images"`
		EgressProxyEnabled    *bool    `json:"egress_proxy_enabled"`
		DebugUI               *string  `json:"debug_ui"`
	}

	var parsed labsJSON
	if len(raw) > 2 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return LabOrgConfig{}, fmt.Errorf("labs.Repo.GetOrgConfig: unmarshal: %w", err)
		}
		if parsed.MaxConcurrentSessions != nil {
			cfg.MaxConcurrentSessions = *parsed.MaxConcurrentSessions
		}
		if parsed.MaxSessionDuration != nil {
			cfg.MaxSessionDuration = *parsed.MaxSessionDuration
		}
		cfg.AllowedImages = parsed.AllowedImages
		cfg.DebugUI = resolveDebugUI(parsed.DebugUI)
		if parsed.EgressProxyEnabled != nil {
			cfg.EgressProxyEnabled = *parsed.EgressProxyEnabled
		}
	}

	return cfg, nil
}

type CreateSessionParams struct {
	ReleaseID     *string
	LabID         string
	TaskVersionID string
	UserID        string
	OrgID         string
	ExpiresAt     time.Time
	IsTest        bool

	ModuleID *string

	VariantKey *string

	MissionStartedAt *time.Time
}

const sessionColumns = `id, lab_id, task_version_id, user_id, org_id, container_id, container_host,
		status, reset_count, score, is_test, started_at, expires_at, paused_seconds, paused_at,
		completed_at, last_active_at, end_reason, provision_error, module_id, variant_key,
		required_passed_at, mission_started_at`

func scanSession(row pgx.Row) (*LabSession, error) {
	var s LabSession
	err := row.Scan(
		&s.ID, &s.LabID, &s.TaskVersionID, &s.UserID, &s.OrgID,
		&s.ContainerID, &s.ContainerHost, &s.Status, &s.ResetCount, &s.Score,
		&s.IsTest, &s.StartedAt, &s.ExpiresAt, &s.PausedSeconds, &s.PausedAt,
		&s.CompletedAt, &s.LastActiveAt, &s.EndReason, &s.ProvisionError, &s.ModuleID, &s.VariantKey,
		&s.RequiredPassedAt, &s.MissionStartedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repo) CreateSession(ctx context.Context, tx pgx.Tx, params CreateSessionParams) (*LabSession, error) {
	s, err := scanSession(tx.QueryRow(ctx, `
		INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, expires_at, is_test, module_id, variant_key, mission_started_at, release_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING `+sessionColumns,
		params.LabID, params.TaskVersionID, params.UserID, params.OrgID,
		params.ExpiresAt, params.IsTest, params.ModuleID, params.VariantKey, params.MissionStartedAt, params.ReleaseID,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrSessionActive
		}
		return nil, fmt.Errorf("labs.Repo.CreateSession: %w", err)
	}
	return s, nil
}

func (r *Repo) GetSession(ctx context.Context, sessionID, userID string) (*LabSession, error) {
	s, err := scanSession(r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM lab_sessions WHERE id=$1 AND user_id=$2`, sessionID, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetSession: %w", err)
	}
	return s, nil
}

func (r *Repo) GetSessionByID(ctx context.Context, sessionID string) (*LabSession, error) {
	s, err := scanSession(r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM lab_sessions WHERE id=$1`, sessionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetSessionByID: %w", err)
	}
	return s, nil
}

func (r *Repo) ListActiveSessions(ctx context.Context, userID string) ([]ActiveLabSession, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.lab_id, l.title, l.lab_type, s.status, s.started_at, s.expires_at, s.last_active_at
		FROM lab_sessions s
		JOIN lab_definitions l ON l.id = s.lab_id
		WHERE s.user_id=$1 AND s.is_test=false AND s.status IN ('provisioning','running','paused')
		ORDER BY s.last_active_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListActiveSessions: %w", err)
	}
	defer rows.Close()

	sessions := []ActiveLabSession{}
	for rows.Next() {
		var s ActiveLabSession
		if err := rows.Scan(
			&s.SessionID, &s.LabID, &s.LabTitle, &s.LabType,
			&s.Status, &s.StartedAt, &s.ExpiresAt, &s.LastActiveAt,
		); err != nil {
			return nil, fmt.Errorf("labs.Repo.ListActiveSessions: scan: %w", err)
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("labs.Repo.ListActiveSessions: rows: %w", err)
	}
	return sessions, nil
}

func (r *Repo) GetActiveSessionForLab(ctx context.Context, userID, labID string) (*LabSession, error) {
	s, err := scanSession(r.pool.QueryRow(ctx, `
		SELECT `+sessionColumns+`
		FROM lab_sessions
		WHERE user_id=$1 AND lab_id=$2 AND status IN ('provisioning','running','paused')
		LIMIT 1`,
		userID, labID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetActiveSessionForLab: %w", err)
	}
	return s, nil
}

const NonTerminalStatusSQL = "status IN ('provisioning','running','paused')"

func (r *Repo) UpdateSessionRunning(ctx context.Context, sessionID, containerID, containerHost string) error {
	tag, err := r.pool.Exec(ctx,
		"UPDATE lab_sessions SET status='running', container_id=$2, container_host=$3, last_active_at=now(), running_at=now() WHERE id=$1 AND status='provisioning'",
		sessionID, containerID, containerHost,
	)
	if err != nil {
		return fmt.Errorf("labs.Repo.UpdateSessionRunning: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionTerminal
	}
	return nil
}

func (r *Repo) SwapSessionContainer(ctx context.Context, tx pgx.Tx, sessionID, containerID, containerHost string, resetCount int) error {
	tag, err := tx.Exec(ctx, `
		UPDATE lab_sessions
		SET container_id = $2, container_host = $3, reset_count = $4,
		    status = 'running', paused_at = NULL, last_active_at = now()
		WHERE id = $1 AND status IN ('running','paused')`,
		sessionID, containerID, containerHost, resetCount,
	)
	if err != nil {
		return fmt.Errorf("labs.Repo.SwapSessionContainer: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionTerminal
	}
	return nil
}

func (r *Repo) UpdateSessionRepoClone(ctx context.Context, sessionID, status string, cloneErr *string) error {
	if _, err := r.pool.Exec(ctx,
		"UPDATE lab_sessions SET repo_clone_status=$2, repo_clone_error=$3 WHERE id=$1",
		sessionID, status, cloneErr,
	); err != nil {
		return fmt.Errorf("labs.Repo.UpdateSessionRepoClone: %w", err)
	}
	return nil
}

func (r *Repo) UpdateSessionStatus(ctx context.Context, sessionID, status string) error {
	tag, err := r.pool.Exec(ctx,
		"UPDATE lab_sessions SET status=$2 WHERE id=$1 AND "+NonTerminalStatusSQL,
		sessionID, status,
	)
	if err != nil {
		return fmt.Errorf("labs.Repo.UpdateSessionStatus: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionTerminal
	}
	return nil
}

func (r *Repo) PauseSession(ctx context.Context, sessionID string) error {
	if _, err := r.pool.Exec(ctx,
		"UPDATE lab_sessions SET status='paused', paused_at=now() WHERE id=$1 AND status='running'",
		sessionID,
	); err != nil {
		return fmt.Errorf("labs.Repo.PauseSession: %w", err)
	}
	return nil
}

func (r *Repo) ResumeFromPause(ctx context.Context, sessionID string) error {
	if _, err := r.pool.Exec(ctx, `
		UPDATE lab_sessions
		SET status='running',
		    paused_seconds = paused_seconds + GREATEST(0, EXTRACT(EPOCH FROM (now() - paused_at))::int),
		    paused_at = NULL,
		    last_active_at = now()
		WHERE id=$1 AND status='paused'`,
		sessionID,
	); err != nil {
		return fmt.Errorf("labs.Repo.ResumeFromPause: %w", err)
	}
	return nil
}

func (r *Repo) UpdateSessionCompleted(ctx context.Context, tx pgx.Tx, sessionID, endReason string) (score int, err error) {
	err = tx.QueryRow(ctx,
		"UPDATE lab_sessions SET status='completed', completed_at=now(), end_reason=NULLIF($2,''), paused_at=NULL WHERE id=$1 AND "+NonTerminalStatusSQL+" RETURNING score",
		sessionID, endReason,
	).Scan(&score)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrSessionTerminal
	}
	if err != nil {
		return 0, fmt.Errorf("labs.Repo.UpdateSessionCompleted: %w", err)
	}
	return score, nil
}

func (r *Repo) CloseSessionAtDeadline(ctx context.Context, sessionID, endReason string) (string, error) {
	var status string
	err := r.pool.QueryRow(ctx, `
		UPDATE lab_sessions
		SET status = CASE WHEN required_passed_at IS NOT NULL THEN 'completed' ELSE 'expired' END,
		    completed_at = CASE WHEN required_passed_at IS NOT NULL THEN now() ELSE completed_at END,
		    end_reason = $2,
		    paused_at = NULL
		WHERE id=$1 AND `+NonTerminalStatusSQL+`
		RETURNING status`,
		sessionID, endReason,
	).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("labs.Repo.CloseSessionAtDeadline: %w", err)
	}
	return status, nil
}

func (r *Repo) MarkRequiredPassed(ctx context.Context, tx pgx.Tx, sessionID string) (first bool, err error) {
	tag, err := tx.Exec(ctx,
		"UPDATE lab_sessions SET required_passed_at=now() WHERE id=$1 AND required_passed_at IS NULL", sessionID)
	if err != nil {
		return false, fmt.Errorf("labs.Repo.MarkRequiredPassed: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *Repo) SetWriteupReview(ctx context.Context, sessionID string, review any) error {
	raw, err := json.Marshal(review)
	if err != nil {
		return fmt.Errorf("labs.Repo.SetWriteupReview: marshal: %w", err)
	}
	if _, err := r.pool.Exec(ctx, "UPDATE lab_sessions SET writeup_review=$2 WHERE id=$1", sessionID, raw); err != nil {
		return fmt.Errorf("labs.Repo.SetWriteupReview: %w", err)
	}
	return nil
}

func (r *Repo) SetStudentDiff(ctx context.Context, sessionID, diff string) error {
	if _, err := r.pool.Exec(ctx, "UPDATE lab_sessions SET student_diff=$2 WHERE id=$1", sessionID, diff); err != nil {
		return fmt.Errorf("labs.Repo.SetStudentDiff: %w", err)
	}
	return nil
}

func (r *Repo) GetSessionDebriefExtras(ctx context.Context, sessionID string) (review json.RawMessage, diff string, err error) {
	var d *string
	if err := r.pool.QueryRow(ctx,
		"SELECT writeup_review, student_diff FROM lab_sessions WHERE id=$1", sessionID,
	).Scan(&review, &d); err != nil {
		return nil, "", fmt.Errorf("labs.Repo.GetSessionDebriefExtras: %w", err)
	}
	if d != nil {
		diff = *d
	}
	return review, diff, nil
}

func (r *Repo) UpdateSessionFailed(ctx context.Context, sessionID, endReason string, provisionErr *string) error {
	tag, err := r.pool.Exec(ctx,
		"UPDATE lab_sessions SET status='failed', end_reason=$2, provision_error=$3 WHERE id=$1 AND "+NonTerminalStatusSQL,
		sessionID, endReason, provisionErr,
	)
	if err != nil {
		return fmt.Errorf("labs.Repo.UpdateSessionFailed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionTerminal
	}
	return nil
}

func (r *Repo) EndSessionEarly(ctx context.Context, tx pgx.Tx, sessionID string) error {
	tag, err := tx.Exec(ctx,
		"UPDATE lab_sessions SET status='expired', end_reason=$2, paused_at=NULL WHERE id=$1 AND "+NonTerminalStatusSQL,
		sessionID, EndReasonUserEnded,
	)
	if err != nil {
		return fmt.Errorf("labs.Repo.EndSessionEarly: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSessionTerminal
	}
	return nil
}

func (r *Repo) LockSessionStatus(ctx context.Context, tx pgx.Tx, sessionID string) (string, error) {
	var status string
	if err := tx.QueryRow(ctx, "SELECT status FROM lab_sessions WHERE id=$1 FOR UPDATE", sessionID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("labs.Repo.LockSessionStatus: %w", err)
	}
	return status, nil
}

func (r *Repo) OrgOwnersAndAdmins(ctx context.Context, orgID string) ([]string, error) {
	ids, err := authz.NewRepo(r.pool).OrgPermissionHolders(ctx, orgID, "admin.manage_org")
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.OrgOwnersAndAdmins: %w", err)
	}
	return ids, nil
}

func (r *Repo) CountRecentProvisionFailures(ctx context.Context, labID string, window time.Duration) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM lab_sessions
		 WHERE lab_id=$1
		   AND end_reason IN ('provision_timeout', 'provision_failed')
		   AND started_at > now() - $2::interval`,
		labID, fmt.Sprintf("%d seconds", int(window.Seconds())),
	).Scan(&n); err != nil {
		return 0, fmt.Errorf("labs.Repo.CountRecentProvisionFailures: %w", err)
	}
	return n, nil
}

func (r *Repo) ResetTaskCompletions(ctx context.Context, tx pgx.Tx, sessionID string) error {
	if _, err := tx.Exec(ctx,
		"DELETE FROM lab_task_completions WHERE session_id=$1", sessionID,
	); err != nil {
		return fmt.Errorf("labs.Repo.ResetTaskCompletions: %w", err)
	}
	return nil
}

func (r *Repo) ZeroSessionScore(ctx context.Context, tx pgx.Tx, sessionID string) error {
	if _, err := tx.Exec(ctx,
		"UPDATE lab_sessions SET score=0, required_passed_at=NULL, writeup_review=NULL WHERE id=$1", sessionID,
	); err != nil {
		return fmt.Errorf("labs.Repo.ZeroSessionScore: %w", err)
	}
	return nil
}

func (r *Repo) GetTaskCompletions(ctx context.Context, sessionID string) ([]LabTaskCompletion, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, session_id, task_version_item_id, status, attempts, hints_used, completed_at FROM lab_task_completions WHERE session_id=$1 ORDER BY task_version_item_id",
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.GetTaskCompletions: %w", err)
	}
	defer rows.Close()
	completions := make([]LabTaskCompletion, 0)
	for rows.Next() {
		var c LabTaskCompletion
		if err := rows.Scan(&c.ID, &c.SessionID, &c.TaskID, &c.Status, &c.Attempts, &c.HintsUsed, &c.CompletedAt); err != nil {
			return nil, fmt.Errorf("labs.Repo.GetTaskCompletions: scan: %w", err)
		}
		completions = append(completions, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("labs.Repo.GetTaskCompletions: rows: %w", err)
	}
	return completions, nil
}

func (r *Repo) EnsureTaskCompletion(ctx context.Context, sessionID, taskID string) error {
	if _, err := r.pool.Exec(ctx,
		"INSERT INTO lab_task_completions (session_id, task_version_item_id) VALUES ($1,$2) ON CONFLICT (session_id, task_version_item_id) DO NOTHING",
		sessionID, taskID,
	); err != nil {
		return fmt.Errorf("labs.Repo.EnsureTaskCompletion: %w", err)
	}
	return nil
}

func (r *Repo) IncrementTaskAttempts(ctx context.Context, sessionID, taskID string) (int, error) {
	var attempts int
	if err := r.pool.QueryRow(ctx,
		"UPDATE lab_task_completions SET attempts = attempts + 1 WHERE session_id=$1 AND task_version_item_id=$2 RETURNING attempts",
		sessionID, taskID,
	).Scan(&attempts); err != nil {
		return 0, fmt.Errorf("labs.Repo.IncrementTaskAttempts: %w", err)
	}
	return attempts, nil
}

func penalizedPoints(points, hintsUsed, hintPenaltyPct int) int {
	return max(0, points-(hintsUsed*points*hintPenaltyPct/100))
}

func (r *Repo) MarkTaskPassed(ctx context.Context, tx pgx.Tx, sessionID, taskID string, points, hintsUsed, hintPenaltyPct int) (scoreAdded int, err error) {
	scoreAdded = penalizedPoints(points, hintsUsed, hintPenaltyPct)

	tag, err := tx.Exec(ctx,
		"UPDATE lab_task_completions SET status='passed', completed_at=now() WHERE session_id=$1 AND task_version_item_id=$2 AND status='pending'",
		sessionID, taskID,
	)
	if err != nil {
		return 0, fmt.Errorf("labs.Repo.MarkTaskPassed: update completion: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return 0, ErrTaskAlreadyPassed
	}

	if _, err := tx.Exec(ctx,
		"UPDATE lab_sessions SET score = score + $2 WHERE id=$1",
		sessionID, scoreAdded,
	); err != nil {
		return 0, fmt.Errorf("labs.Repo.MarkTaskPassed: update score: %w", err)
	}

	return scoreAdded, nil
}

func (r *Repo) MarkTaskSkipped(ctx context.Context, sessionID, taskID string) error {
	if _, err := r.pool.Exec(ctx,
		"UPDATE lab_task_completions SET status='skipped' WHERE session_id=$1 AND task_version_item_id=$2 AND status='pending'",
		sessionID, taskID,
	); err != nil {
		return fmt.Errorf("labs.Repo.MarkTaskSkipped: %w", err)
	}
	return nil
}

func (r *Repo) IncrementHintsUsed(ctx context.Context, sessionID, taskID string) (int, error) {
	var hintsUsed int
	if err := r.pool.QueryRow(ctx,
		"UPDATE lab_task_completions SET hints_used = hints_used + 1 WHERE session_id=$1 AND task_version_item_id=$2 RETURNING hints_used",
		sessionID, taskID,
	).Scan(&hintsUsed); err != nil {
		return 0, fmt.Errorf("labs.Repo.IncrementHintsUsed: %w", err)
	}
	return hintsUsed, nil
}

func (r *Repo) GetAIInteractionByCacheKey(ctx context.Context, cacheKey string) (*LabAIInteraction, error) {
	var ai LabAIInteraction
	err := r.pool.QueryRow(ctx, `
		SELECT id, session_id, task_id, interaction_type, hint_level, cache_key, prompt, response, tokens_used, created_at
		FROM lab_ai_interactions WHERE cache_key=$1`,
		cacheKey,
	).Scan(&ai.ID, &ai.SessionID, &ai.TaskID, &ai.InteractionType, &ai.HintLevel, &ai.CacheKey, &ai.Prompt, &ai.Response, &ai.TokensUsed, &ai.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("labs.Repo.GetAIInteractionByCacheKey: %w", err)
	}
	return &ai, nil
}

func (r *Repo) InsertAIInteraction(ctx context.Context, in *LabAIInteraction) error {
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO lab_ai_interactions (session_id, task_id, interaction_type, hint_level, cache_key, prompt, response, tokens_used)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (cache_key) WHERE cache_key IS NOT NULL DO NOTHING`,
		in.SessionID, in.TaskID, in.InteractionType, in.HintLevel, in.CacheKey, in.Prompt, in.Response, in.TokensUsed,
	); err != nil {
		return fmt.Errorf("labs.Repo.InsertAIInteraction: %w", err)
	}
	return nil
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repo) CountPassedNonOptionalTasks(ctx context.Context, q rowQuerier, sessionID string, nonOptionalTaskIDs []string) (int, error) {
	if len(nonOptionalTaskIDs) == 0 {
		return 0, nil
	}
	var count int
	if err := q.QueryRow(ctx,
		"SELECT COUNT(*) FROM lab_task_completions WHERE session_id=$1 AND task_version_item_id = ANY($2) AND status='passed'",
		sessionID, nonOptionalTaskIDs,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("labs.Repo.CountPassedNonOptionalTasks: %w", err)
	}
	return count, nil
}

type VariantRecord struct {
	BuildID, VariantKey                              string
	WorkspaceKey, WorkspaceSHA, GraderKey, GraderSHA string
	BriefMD                                          string
	ProtectedManifest                                json.RawMessage
	AppPorts                                         []int
	IDEPort                                          int
	Payload                                          json.RawMessage
}

func (r *Repo) ListVariantKeys(ctx context.Context, buildID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT variant_key FROM lab_build_variants WHERE build_id=$1 ORDER BY variant_key`, buildID)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListVariantKeys: %w", err)
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, fmt.Errorf("labs.Repo.ListVariantKeys: scan: %w", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("labs.Repo.ListVariantKeys: rows: %w", err)
	}
	return keys, nil
}

func (r *Repo) GetVariantRecord(ctx context.Context, buildID, variantKey string) (*VariantRecord, error) {
	var v VariantRecord
	err := r.pool.QueryRow(ctx, `
		SELECT build_id, variant_key, workspace_bundle_key, workspace_bundle_sha256,
		       grader_bundle_key, grader_bundle_sha256, brief_md, protected_manifest,
		       app_ports, ide_port, payload
		FROM lab_build_variants WHERE build_id=$1 AND variant_key=$2`, buildID, variantKey,
	).Scan(&v.BuildID, &v.VariantKey, &v.WorkspaceKey, &v.WorkspaceSHA, &v.GraderKey, &v.GraderSHA,
		&v.BriefMD, &v.ProtectedManifest, &v.AppPorts, &v.IDEPort, &v.Payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("labs.Repo.GetVariantRecord: %w", err)
	}
	return &v, nil
}

func (r *Repo) TaskVersionBuildID(ctx context.Context, taskVersionID string) (*string, error) {
	var id *string
	err := r.pool.QueryRow(ctx, `SELECT build_id FROM lab_task_versions WHERE id=$1`, taskVersionID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("labs.Repo.TaskVersionBuildID: %w", err)
	}
	return id, nil
}

func (r *Repo) UpdateSessionVariantKey(ctx context.Context, tx pgx.Tx, sessionID, variantKey string) error {
	if _, err := tx.Exec(ctx, "UPDATE lab_sessions SET variant_key=$2 WHERE id=$1", sessionID, variantKey); err != nil {
		return fmt.Errorf("labs.Repo.UpdateSessionVariantKey: %w", err)
	}
	return nil
}

func (r *Repo) ListCatalog(ctx context.Context, orgID, userID string, f CatalogFilter) ([]LabCatalogEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.title, l.lab_type, m.stack, m.category, m.difficulty, m.skills, l.max_duration,
		       COALESCE((
		         SELECT CASE
		                  WHEN bool_or(s.status = 'completed') THEN 'completed'
		                  WHEN bool_or(s.status IN ('provisioning','running','paused')) THEN 'in_progress'
		                  ELSE 'not_started'
		                END
		         FROM lab_sessions s WHERE s.lab_id = l.id AND s.user_id = $2
		       ), 'not_started'),
		       (SELECT MAX(s.score) FROM lab_sessions s
		         WHERE s.lab_id = l.id AND s.user_id = $2 AND s.status = 'completed')
		FROM lab_definitions l
		JOIN lab_catalog_meta m ON m.lab_id = l.id
		WHERE l.is_published = true
		  AND (l.org_id = $1 OR l.library_visibility = 'platform')
		  AND ($3 = '' OR l.lab_type = $3)
		  AND ($4 = '' OR m.stack = $4)
		  AND ($5 = '' OR m.category = $5)
		  AND ($6 = '' OR m.difficulty = $6)
		  AND ($7 = '' OR l.title ILIKE '%' || $7 || '%' OR array_to_string(m.skills, ' ') ILIKE '%' || $7 || '%')
		ORDER BY l.title`,
		orgID, userID, f.Kind, f.Stack, f.Category, f.Difficulty, f.Search)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListCatalog: %w", err)
	}
	defer rows.Close()
	out := []LabCatalogEntry{}
	for rows.Next() {
		var e LabCatalogEntry
		if err := rows.Scan(&e.LabID, &e.Title, &e.LabType, &e.Stack, &e.Category, &e.Difficulty, &e.Skills, &e.MaxDuration, &e.Status, &e.BestScore); err != nil {
			return nil, fmt.Errorf("labs.Repo.ListCatalog: scan: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("labs.Repo.ListCatalog: rows: %w", err)
	}
	return out, nil
}

func (r *Repo) CountWriteupReviews(ctx context.Context, sessionID string) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM lab_ai_interactions WHERE session_id=$1 AND interaction_type='writeup_review'`,
		sessionID).Scan(&n); err != nil {
		return 0, fmt.Errorf("labs.Repo.CountWriteupReviews: %w", err)
	}
	return n, nil
}

func (r *Repo) GetModuleCourseID(ctx context.Context, moduleID string) (string, error) {
	var courseID string
	if err := r.pool.QueryRow(ctx, `SELECT course_id FROM course_modules WHERE id = $1`, moduleID).Scan(&courseID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("labs.Repo.GetModuleCourseID: %w", err)
	}
	return courseID, nil
}

func (r *Repo) CanAccessLab(ctx context.Context, userID, orgID string, lab *LabDefinition, moduleID *string) (bool, error) {
	var courseID *string
	freePreview := false
	switch {
	case moduleID != nil:
		var cid string
		err := r.pool.QueryRow(ctx, `
			SELECT cm.course_id, cm.is_free_preview
			FROM course_modules cm JOIN courses c ON c.id = cm.course_id
			WHERE cm.id=$1 AND cm.deleted_at IS NULL AND c.org_id=$2`,
			*moduleID, orgID).Scan(&cid, &freePreview)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return false, nil
			}
			return false, fmt.Errorf("labs.Repo.CanAccessLab: module: %w", err)
		}
		courseID = &cid
	case lab.Scope != ScopeStandalone:
		courseID = lab.CourseID
	default:
		return r.canAccessStandaloneLab(ctx, userID, orgID, lab.ID)
	}
	if freePreview {
		return true, nil
	}
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM acting_permissions WHERE org_id=$1 AND user_id=$2 AND code='courses.edit')
		    OR ($3::uuid IS NOT NULL AND EXISTS(SELECT 1 FROM enrollments WHERE user_id=$2 AND course_id=$3::uuid))`,
		orgID, userID, courseID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("labs.Repo.CanAccessLab: %w", err)
	}
	return ok, nil
}

func (r *Repo) canAccessStandaloneLab(ctx context.Context, userID, orgID, labID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM acting_permissions WHERE org_id=$1 AND user_id=$2 AND code IN ('courses.edit','labauthor.compose'))
		    OR EXISTS(SELECT 1 FROM course_modules cm JOIN enrollments e ON e.course_id = cm.course_id
		              WHERE cm.lab_id=$3 AND cm.deleted_at IS NULL AND e.user_id=$2)
		    OR EXISTS(SELECT 1 FROM path_items pi JOIN user_paths up ON up.path_id = pi.path_id
		              WHERE pi.resource_type='lab' AND pi.resource_id=$3 AND up.user_id=$2)
		    OR EXISTS(SELECT 1 FROM project_assignments pa JOIN project_team_members tm ON tm.assignment_id = pa.id
		              WHERE pa.lab_id=$3 AND tm.user_id=$2)`,
		orgID, userID, labID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("labs.Repo.canAccessStandaloneLab: %w", err)
	}
	return ok, nil
}

func (r *Repo) PlacementModuleID(ctx context.Context, labID, orgID string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		SELECT cm.id
		FROM course_modules cm
		JOIN course_sections s ON s.id = cm.section_id
		JOIN courses c ON c.id = cm.course_id
		WHERE cm.lab_id = $1 AND c.org_id = $2 AND cm.deleted_at IS NULL
		ORDER BY s.position, cm.position
		LIMIT 1`, labID, orgID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("labs.Repo.PlacementModuleID: %w", err)
	}
	return id, nil
}
