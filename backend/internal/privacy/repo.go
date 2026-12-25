package privacy

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/storage"
)

type Repo struct {
	pool  *pgxpool.Pool
	store storage.StorageClient
}

func NewRepo(pool *pgxpool.Pool, store storage.StorageClient) *Repo {
	return &Repo{pool: pool, store: store}
}

type exportQuery struct {
	key   string
	query string
}

var exportQueries = []exportQuery{
	{"profile", `SELECT id, name, email, avatar_url, platform_role, created_at FROM users WHERE id = $1`},
	{"org_memberships", `SELECT org_id, role, created_at FROM org_members WHERE user_id = $1`},
	{"course_purchases", `SELECT id, course_id, amount_cents, discount_cents, currency, status, purchased_at
	                        FROM purchases WHERE user_id = $1 AND product_type = 'course'`},
	{"assessment_attempts", `SELECT id, assessment_id, status, score, percentage, created_at
	                          FROM assessment_attempts WHERE user_id = $1`},
	{"support_tickets", `SELECT id, subject, category, status, created_at FROM conversations WHERE requester_id = $1 AND kind = 'support'`},
	{"legal_acceptances", `SELECT doc_type, version, accepted_at FROM legal_acceptances WHERE user_id = $1`},
	{"auth_events", `SELECT event, ip, ts FROM auth_events WHERE user_id = $1 ORDER BY ts`},

	{"workspace_interests", `SELECT project_id, name, email, skills, portfolio_url, message, status, created_at
	                          FROM project_interests WHERE user_id = $1`},
	{"workspace_memberships", `SELECT project_id, role, status, joined_at FROM project_members WHERE user_id = $1`},
	{"tutor_memory", `SELECT org_id, enabled, summary, weak_topics, updated_at FROM tutor_memory WHERE user_id = $1`},
	{"contest_submissions", `SELECT contest_id, problem_id, language, source_code, status, tests_passed, tests_total, runtime_ms, created_at
	                          FROM contest_submissions WHERE user_id = $1`},
}

var exportSkippedTables = map[string]bool{
	"org_members": true, "purchases": true, "assessment_attempts": true,
	"conversations": true, "legal_acceptances": true, "project_members": true,
	"auth_tokens": true, "refresh_tokens": true, "jti_blocklist": true,
	"webauthn_credentials": true, "social_accounts": true, "mcp_connections": true,
	"gitlab_connections": true, "idempotency_keys": true,
}

func (r *Repo) ExportData(ctx context.Context, userID string) (map[string]any, error) {
	out := make(map[string]any, len(exportQueries))
	for _, eq := range exportQueries {
		rows, err := r.pool.Query(ctx, eq.query, userID)
		if err != nil {
			return nil, fmt.Errorf("privacy: export %s: %w", eq.key, err)
		}
		section, err := pgx.CollectRows(rows, pgx.RowToMap)
		if err != nil {
			return nil, fmt.Errorf("privacy: export %s scan: %w", eq.key, err)
		}
		out[eq.key] = section
	}

	tables, err := userCascadeTables(ctx, r.pool)
	if err != nil {
		return nil, err
	}
	for _, t := range tables {
		if exportSkippedTables[t.table] {
			continue
		}
		stmt := "SELECT to_jsonb(t) FROM " + pgx.Identifier{t.schema, t.table}.Sanitize() +
			" t WHERE " + pgx.Identifier{t.column}.Sanitize() + " = $1"
		rows, err := r.pool.Query(ctx, stmt, userID)
		if err != nil {
			return nil, fmt.Errorf("privacy: export %s: %w", t.table, err)
		}
		section, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		if err != nil {
			return nil, fmt.Errorf("privacy: export %s scan: %w", t.table, err)
		}
		if len(section) > 0 {
			out[t.table] = section
		}
	}
	return out, nil
}

const DeletionReason = "self-service account deletion (data erasure request)"

var retainedUserTables = map[string]string{
	"purchases":             "financial record",
	"session_credit_ledger": "financial record",
	"coupon_redemptions":    "financial record",
	"earnings":              "financial record",
	"payouts":               "financial record",
	"subscriptions":         "financial record",

	"legal_acceptances": "proof of consent",

	"certificates":             "issued credential, publicly verifiable",
	"assessment_attempts":      "org assessment record",
	"attempt_events":           "org assessment record",
	"enrollments":              "org enrolment record",
	"module_progress":          "org progress record",
	"group_members":            "org group roster",
	"org_members":              "org membership roster",
	"meeting_attendance":       "org attendance record",
	"session_attendance":       "org attendance record",
	"homework_submissions":     "org assessment record",
	"peer_reviews":             "org assessment record",
	"mentor_sessions":          "counterparty's session record",
	"messages":                 "other participants' conversation history",
	"conversations":            "support ticket history",
	"content_reports":          "moderation record",
	"change_requests":          "workspace review record",
	"brief_approvals":          "workspace review record",
	"courses":                  "org-owned course content",
	"project_applications":     "workspace record",
	"project_design_proposals": "workspace record",
	"project_design_votes":     "workspace record",
	"project_members":          "workspace roster",
	"project_team_members":     "workspace roster",
	"work_item_assignees":      "workspace record",
	"interview_exp_entries":    "shared interview content",
	"interview_exp_posts":      "shared interview content",
	"interview_exp_qna":        "shared interview content",
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type userFKTable struct {
	schema, table, column string
}

func userCascadeTables(ctx context.Context, q querier) ([]userFKTable, error) {
	rows, err := q.Query(ctx, `
		SELECT n.nspname, cl.relname, a.attname
		FROM pg_constraint c
		JOIN pg_class cl ON cl.oid = c.conrelid
		JOIN pg_namespace n ON n.oid = cl.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
		WHERE c.contype = 'f'
		  AND c.confrelid = 'public.users'::regclass
		  AND c.confdeltype = 'c'
		  AND array_length(c.conkey, 1) = 1
		ORDER BY cl.relname, a.attname`)
	if err != nil {
		return nil, fmt.Errorf("privacy: list user fk tables: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (userFKTable, error) {
		var t userFKTable
		err := row.Scan(&t.schema, &t.table, &t.column)
		return t, err
	})
}

func endSubscriptions(ctx context.Context, tx pgx.Tx, userID string) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key, max_retries)
		 SELECT 'subscriptions.cancel', 'queued', 2, jsonb_build_object('provider', provider, 'ref', provider_ref),
		        'subscription-cancel:' || provider || ':' || provider_ref, 10
		   FROM subscriptions WHERE user_id = $1 AND ended_at IS NULL AND provider_ref IS NOT NULL
		 ON CONFLICT (idempotency_key) DO NOTHING`, userID); err != nil {
		return fmt.Errorf("queue subscription cancel: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE subscriptions SET status = 'canceled', ended_at = now(), past_due_since = NULL, pending_price_id = NULL, updated_at = now()
		  WHERE user_id = $1 AND ended_at IS NULL`, userID); err != nil {
		return fmt.Errorf("end subscriptions: %w", err)
	}
	return nil
}

func (r *Repo) AnonymizeAndDeletePII(ctx context.Context, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("privacy: anonymize: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var oldEmail string
	if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&oldEmail); err != nil {
		return fmt.Errorf("privacy: anonymize: read email: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM project_interests WHERE user_id = $1 OR lower(email) = lower($2)`,
		userID, oldEmail,
	); err != nil {
		return fmt.Errorf("privacy: delete project interests: %w", err)
	}

	blobKeys, err := captureBlobKeys(ctx, tx, userID)
	if err != nil {
		return err
	}

	var avatarURL string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(avatar_url, '') FROM users WHERE id = $1`, userID).Scan(&avatarURL); err != nil {
		return fmt.Errorf("privacy: anonymize: read avatar: %w", err)
	}
	if key := avatarBlobKey(avatarURL, userID); key != "" {
		blobKeys = append(blobKeys, key)
	}

	if err := endSubscriptions(ctx, tx, userID); err != nil {
		return fmt.Errorf("privacy: %w", err)
	}

	tables, err := userCascadeTables(ctx, tx)
	if err != nil {
		return err
	}
	for _, t := range tables {
		if _, keep := retainedUserTables[t.table]; keep {
			continue
		}
		stmt := "DELETE FROM " + pgx.Identifier{t.schema, t.table}.Sanitize() +
			" WHERE " + pgx.Identifier{t.column}.Sanitize() + " = $1"
		if _, err := tx.Exec(ctx, stmt, userID); err != nil {
			return fmt.Errorf("privacy: erase %s: %w", t.table, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM audit_logs WHERE source = 'mcp' AND actor_user_id = $1`, userID); err != nil {
		return fmt.Errorf("privacy: delete mcp action log: %w", err)
	}

	if err := session.RevokeAllTokens(ctx, tx, userID); err != nil {
		return fmt.Errorf("privacy: revoke refresh tokens: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE users
		 SET name = 'Deleted User',
		     email = 'deleted-' || id || '@deleted.mindforge.local',
		     avatar_url = NULL,
		     password_hash = NULL,
		     status = 'deactivated',
		     status_reason = $2,
		     status_changed_at = now(),
		     session_version = session_version + 1,
		     updated_at = now()
		WHERE id = $1`,
		userID, DeletionReason,
	); err != nil {
		return fmt.Errorf("privacy: anonymize user: %w", err)
	}

	for _, key := range blobKeys {
		if err := r.store.Delete(ctx, key); err != nil {
			return fmt.Errorf("privacy: delete capture blob: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("privacy: anonymize: commit: %w", err)
	}
	return nil
}

func (r *Repo) ErasedUserIDs(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text FROM users WHERE status_reason = $1 ORDER BY id`, DeletionReason)
	if err != nil {
		return nil, fmt.Errorf("privacy: list erased users: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("privacy: list erased users: %w", err)
	}
	return ids, nil
}

func (r *Repo) ReErase(ctx context.Context, userIDs []string) (int, error) {
	erased := 0
	var firstErr error
	for _, id := range userIDs {
		var reason *string
		err := r.pool.QueryRow(ctx, `SELECT status_reason FROM users WHERE id = $1`, id).Scan(&reason)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && reason != nil && *reason == DeletionReason) {
			continue
		}
		if err == nil {
			err = r.AnonymizeAndDeletePII(ctx, id)
		}
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("privacy: re-erase %s: %w", id, err)
			}
			continue
		}
		erased++
	}
	return erased, firstErr
}

func avatarBlobKey(avatarURL, userID string) string {
	i := strings.Index(avatarURL, "avatars/"+userID+"/")
	if i < 0 {
		return ""
	}
	key, _, _ := strings.Cut(avatarURL[i:], "?")
	return key
}

func captureBlobKeys(ctx context.Context, tx pgx.Tx, userID string) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT storage_key FROM captures WHERE user_id = $1 AND storage_key IS NOT NULL`, userID)
	if err != nil {
		return nil, fmt.Errorf("privacy: list capture blobs: %w", err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("privacy: scan capture blobs: %w", err)
	}
	return keys, nil
}
