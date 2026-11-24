package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Errors returned by the service.
var (
	ErrNotFound = errors.New("knowledge: not found")
	ErrInvalid  = errors.New("knowledge: invalid input")
)

// snapSimilarity is the pg_trgm similarity at which a new label counts as an
// existing point of the same concept.
const snapSimilarity = 0.6

// SRS subject type and source type of a point's review schedule in srs_items.
const srsSubjectPoint = "point"

// Repo owns every SQL statement of the knowledge tables. Methods that take a
// pgx.Tx run inside the caller's transaction.
type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// PointState is one user_concept_state row.
type PointState struct {
	ConceptKey string `json:"concept_key"`
	PointKey   string `json:"point_key"`
	Label      string `json:"label"`
	ClusterKey string `json:"cluster_key"`
	Ref        int    `json:"ref"`
	State
}

// MarshalJSON sends due_at and last_seen_at as null, not 0001-01-01, when unset.
func (p PointState) MarshalJSON() ([]byte, error) {
	type plain PointState
	orNil := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	return json.Marshal(struct {
		plain
		LastSeenAt *time.Time `json:"last_seen_at"`
		DueAt      *time.Time `json:"due_at"`
	}{plain(p), orNil(p.LastSeenAt), orNil(p.DueAt)})
}

// lockPoint serializes writers of one (user, concept, point) until commit.
func lockPoint(ctx context.Context, tx pgx.Tx, userID, concept, point string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		fmt.Sprintf("kp:%s:%d:%s:%s", userID, len(concept), concept, point)); err != nil {
		return fmt.Errorf("lock point: %w", err)
	}
	return nil
}

// snap returns the key of the existing point of concept whose label is most
// similar to label, or "" when none reaches snapSimilarity.
func (r *Repo) snap(ctx context.Context, tx pgx.Tx, userID, concept, label string) (string, error) {
	var key string
	err := tx.QueryRow(ctx,
		`SELECT point_key FROM user_concept_state
		  WHERE user_id = $1 AND concept_key = $2 AND similarity(label, $3) >= $4
		  ORDER BY similarity(label, $3) DESC, ref LIMIT 1`,
		userID, concept, label, snapSimilarity).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("snap label: %w", err)
	}
	return key, nil
}

// ensurePoint creates the state row when missing and assigns the user's next ref.
func (r *Repo) ensurePoint(ctx context.Context, tx pgx.Tx, userID, concept, point, label, cluster string) error {
	if ok, err := r.pointExists(ctx, tx, userID, concept, point); err != nil || ok {
		return err
	}
	// The per-user lock keeps two new points from taking the same ref.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "kref:"+userID); err != nil {
		return fmt.Errorf("lock refs: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref)
		 SELECT $1::uuid, $2::text, $3::text, $4::text, $5::text, COALESCE(MAX(ref), 0) + 1 FROM user_concept_state WHERE user_id = $1::uuid
		 ON CONFLICT (user_id, concept_key, point_key) DO NOTHING`,
		userID, concept, point, label, cluster); err != nil {
		return fmt.Errorf("ensure point: %w", err)
	}
	return nil
}

// Attempt row to append.
type newAttempt struct {
	UserID, OrgID, Concept, Point string
	Outcome                       Outcome
	Level, Quality                int
	Source, ConnID, IdemKey, QFP  string
	ErrType, ErrSig               string
	OccurredAt                    time.Time
}

// insertAttempt appends a row; id is "" when the idempotency key was seen before.
func (r *Repo) insertAttempt(ctx context.Context, tx pgx.Tx, a newAttempt) (string, error) {
	var id string
	err := tx.QueryRow(ctx,
		`INSERT INTO concept_attempts
		   (user_id, org_id, concept_key, point_key, outcome, level, quality, source, conn_id, idem_key, q_fp, err_type, err_sig, occurred_at)
		 VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, ''), NULLIF($12, ''), NULLIF($13, ''), $14)
		 ON CONFLICT (user_id, idem_key, concept_key, point_key) WHERE idem_key IS NOT NULL DO NOTHING
		 RETURNING id`,
		a.UserID, a.OrgID, a.Concept, a.Point, string(a.Outcome), a.Level, a.Quality, a.Source,
		a.ConnID, a.IdemKey, a.QFP, a.ErrType, a.ErrSig, a.OccurredAt).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("insert attempt: %w", err)
	}
	return id, nil
}

// loadAttempts reads a point's whole ledger, voided rows included (the fold skips them).
func (r *Repo) loadAttempts(ctx context.Context, tx pgx.Tx, userID, concept, point string) ([]Attempt, error) {
	rows, err := tx.Query(ctx,
		`SELECT outcome, level, quality, source, COALESCE(conn_id, ''), COALESCE(err_type, ''), COALESCE(err_sig, ''),
		        occurred_at, voided_at IS NOT NULL
		   FROM concept_attempts
		  WHERE user_id = $1 AND concept_key = $2 AND point_key = $3
		  ORDER BY occurred_at, recorded_at, id`, userID, concept, point)
	if err != nil {
		return nil, fmt.Errorf("load attempts: %w", err)
	}
	defer rows.Close()
	out := []Attempt{}
	for rows.Next() {
		var a Attempt
		var outcome string
		if err := rows.Scan(&outcome, &a.Level, &a.Quality, &a.Source, &a.Session, &a.ErrType, &a.ErrSig, &a.OccurredAt, &a.Voided); err != nil {
			return nil, fmt.Errorf("scan attempt: %w", err)
		}
		a.Outcome = Outcome(outcome)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load attempts: %w", err)
	}
	return out, nil
}

// saveState writes the folded state to the cache row and syncs the point's
// srs_items schedule (removed when nothing is scheduled).
func (r *Repo) saveState(ctx context.Context, tx pgx.Tx, userID, concept, point string, s State) error {
	tag, err := tx.Exec(ctx,
		`UPDATE user_concept_state
		    SET level = $4, status = $5, miss_streak = $6, hits = $7, misses = $8,
		        last_err_type = NULLIF($9, ''), last_err_sig = NULLIF($10, ''), rollup = $11,
		        last_seen_at = $12, version = version + 1, updated_at = now()
		  WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`,
		userID, concept, point, s.Level, string(s.Status), s.MissStreak, s.Hits, s.Misses,
		s.LastErrType, s.LastErrSig, s.Rollup, nullTime(s.LastSeenAt))
	if err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	subject := concept + "/" + point
	if s.DueAt.IsZero() {
		if _, err := tx.Exec(ctx,
			`DELETE FROM srs_items WHERE user_id = $1 AND subject_type = $2 AND subject_id = $3`,
			userID, srsSubjectPoint, subject); err != nil {
			return fmt.Errorf("clear schedule: %w", err)
		}
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO srs_items (user_id, subject_type, subject_id, source_type, interval_days, repetitions, ease_factor, due_at, last_reviewed_at)
		 VALUES ($1, $2, $3, $2, $4, $5, $6, $7, $8)
		 ON CONFLICT (user_id, subject_id) WHERE subject_type = 'point'
		 DO UPDATE SET interval_days = EXCLUDED.interval_days, repetitions = EXCLUDED.repetitions,
		               ease_factor = EXCLUDED.ease_factor, due_at = EXCLUDED.due_at,
		               last_reviewed_at = EXCLUDED.last_reviewed_at`,
		userID, srsSubjectPoint, subject, s.IntervalDays, s.Repetitions, s.EaseFactor, s.DueAt, nullTime(s.LastSeenAt)); err != nil {
		return fmt.Errorf("save schedule: %w", err)
	}
	return nil
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// voidAttempt marks one live attempt of the user voided and returns where it was.
func (r *Repo) voidAttempt(ctx context.Context, tx pgx.Tx, userID, attemptID string) (concept, point string, err error) {
	err = tx.QueryRow(ctx,
		`UPDATE concept_attempts SET voided_at = now()
		  WHERE id = $1 AND user_id = $2 AND voided_at IS NULL
		  RETURNING concept_key, point_key`, attemptID, userID).Scan(&concept, &point)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("void attempt: %w", err)
	}
	return concept, point, nil
}

// attemptPoint finds where an attempt lives (for locking before a void).
func (r *Repo) attemptPoint(ctx context.Context, tx pgx.Tx, userID, attemptID string) (concept, point string, err error) {
	err = tx.QueryRow(ctx,
		`SELECT concept_key, point_key FROM concept_attempts WHERE id = $1 AND user_id = $2`,
		attemptID, userID).Scan(&concept, &point)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("find attempt: %w", err)
	}
	return concept, point, nil
}

// mergePoints moves every attempt of from onto into and drops from's cache and schedule.
// Rows whose idempotency key already exists on into are dropped as duplicates.
func (r *Repo) mergePoints(ctx context.Context, tx pgx.Tx, userID, concept, from, into string) error {
	stmts := []struct {
		name, sql string
		args      []any
	}{
		{"drop duplicate attempts", `DELETE FROM concept_attempts f
			WHERE f.user_id = $1 AND f.concept_key = $2 AND f.point_key = $3 AND f.idem_key IS NOT NULL
			  AND EXISTS (SELECT 1 FROM concept_attempts t WHERE t.user_id = f.user_id AND t.concept_key = f.concept_key
			               AND t.point_key = $4 AND t.idem_key = f.idem_key)`, []any{userID, concept, from, into}},
		{"move attempts", `UPDATE concept_attempts SET point_key = $4
			WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`, []any{userID, concept, from, into}},
		{"drop schedule", `DELETE FROM srs_items WHERE user_id = $1 AND subject_type = 'point' AND subject_id = $2`,
			[]any{userID, concept + "/" + from}},
		{"drop state", `DELETE FROM user_concept_state WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`,
			[]any{userID, concept, from}},
	}
	for _, st := range stmts {
		if _, err := tx.Exec(ctx, st.sql, st.args...); err != nil {
			return fmt.Errorf("merge: %s: %w", st.name, err)
		}
	}
	return nil
}

// pointExists reports whether the state row exists.
func (r *Repo) pointExists(ctx context.Context, tx pgx.Tx, userID, concept, point string) (bool, error) {
	var ok bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM user_concept_state WHERE user_id = $1 AND concept_key = $2 AND point_key = $3)`,
		userID, concept, point).Scan(&ok); err != nil {
		return false, fmt.Errorf("point exists: %w", err)
	}
	return ok, nil
}

// getPoint reads one cached point.
func (r *Repo) getPoint(ctx context.Context, q pgx.Tx, userID, concept, point string) (PointState, error) {
	rows, err := q.Query(ctx, pointSelect+` WHERE s.user_id = $1 AND s.concept_key = $2 AND s.point_key = $3`, userID, concept, point)
	if err != nil {
		return PointState{}, fmt.Errorf("get point: %w", err)
	}
	pts, err := pgx.CollectRows(rows, scanPoint)
	if err != nil {
		return PointState{}, fmt.Errorf("get point: %w", err)
	}
	if len(pts) == 0 {
		return PointState{}, ErrNotFound
	}
	return pts[0], nil
}

const pointSelect = `SELECT s.concept_key, s.point_key, s.label, s.cluster_key, s.ref, s.level, s.status, s.miss_streak, s.hits, s.misses,
       COALESCE(s.last_err_type, ''), COALESCE(s.last_err_sig, ''), s.rollup, s.last_seen_at, COALESCE(i.interval_days, 1), i.due_at
  FROM user_concept_state s
  LEFT JOIN srs_items i ON i.user_id = s.user_id AND i.subject_type = 'point' AND i.subject_id = s.concept_key || '/' || s.point_key`

func scanPoint(row pgx.CollectableRow) (PointState, error) {
	var p PointState
	var status string
	var seen, due *time.Time
	if err := row.Scan(&p.ConceptKey, &p.PointKey, &p.Label, &p.ClusterKey, &p.Ref, &p.Level, &status,
		&p.MissStreak, &p.Hits, &p.Misses, &p.LastErrType, &p.LastErrSig, &p.Rollup, &seen, &p.IntervalDays, &due); err != nil {
		return PointState{}, fmt.Errorf("scan point: %w", err)
	}
	p.Status = Status(status)
	if seen != nil {
		p.LastSeenAt = *seen
	}
	if due != nil {
		p.DueAt = *due
	}
	return p, nil
}

// PointFilter narrows a points listing; empty fields match everything.
type PointFilter struct {
	Concept, Cluster string
	Status           Status
}

// ListPoints pages a user's cached points, oldest ref first.
func (r *Repo) ListPoints(ctx context.Context, userID string, f PointFilter, limit, offset int) ([]PointState, error) {
	var sb strings.Builder
	sb.WriteString(pointSelect + ` WHERE s.user_id = $1`)
	args := []any{userID}
	for _, c := range []struct{ col, val string }{{"concept_key", f.Concept}, {"cluster_key", f.Cluster}, {"status", string(f.Status)}} {
		if c.val != "" {
			args = append(args, c.val)
			sb.WriteString(fmt.Sprintf(` AND s.%s = $%d`, c.col, len(args)))
		}
	}
	args = append(args, limit, offset)
	sb.WriteString(fmt.Sprintf(` ORDER BY s.cluster_key, s.ref LIMIT $%d OFFSET $%d`, len(args)-1, len(args)))
	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list points: %w", err)
	}
	pts, err := pgx.CollectRows(rows, scanPoint)
	if err != nil {
		return nil, fmt.Errorf("list points: %w", err)
	}
	if pts == nil {
		pts = []PointState{}
	}
	return pts, nil
}
