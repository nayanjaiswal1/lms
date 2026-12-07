package qbank

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("qbank: not found")

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

const qCols = `id, topic, title, answer, takeaways, importance, status, mastery, attempt_count,
	last_attempt_at, starred, notes, created_at, updated_at`

const importanceRank = `array_position(ARRAY['low','medium','high','critical'], importance)`

func scanQuestion(row pgx.Row) (Question, error) {
	var q Question
	err := row.Scan(&q.ID, &q.Topic, &q.Title, &q.Answer, &q.Takeaways, &q.Importance, &q.Status, &q.Mastery,
		&q.AttemptCount, &q.LastAttemptAt, &q.Starred, &q.Notes, &q.CreatedAt, &q.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Question{}, ErrNotFound
	}
	if q.Takeaways == nil {
		q.Takeaways = []string{}
	}
	return q, err
}

func collectQuestions(rows pgx.Rows, err error) ([]Question, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Question{}
	for rows.Next() {
		q, err := scanQuestion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

const similarTitle = 0.6

func findMatch(ctx context.Context, db querier, userID, fp, title string) (Question, error) {
	q, err := scanQuestion(db.QueryRow(ctx, `SELECT `+qCols+` FROM iq_questions
		WHERE user_id = $1 AND (fp = $2 OR (title % $3 AND similarity(title, $3) >= $4))
		ORDER BY fp = $2 DESC, similarity(title, $3) DESC LIMIT 1`, userID, fp, title, similarTitle))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Question{}, fmt.Errorf("qbank: find match: %w", err)
	}
	return q, err
}

func canonicalTopic(ctx context.Context, db querier, userID, topic string) (string, error) {
	var existing string
	err := db.QueryRow(ctx, `SELECT topic FROM iq_questions WHERE user_id = $1 AND lower(topic) = lower($2) LIMIT 1`,
		userID, topic).Scan(&existing)
	if errors.Is(err, pgx.ErrNoRows) {
		return topic, nil
	}
	if err != nil {
		return "", fmt.Errorf("qbank: topic: %w", err)
	}
	return existing, nil
}

func countQuestions(ctx context.Context, db querier, userID string) (int, error) {
	var n int
	err := db.QueryRow(ctx, `SELECT count(*) FROM iq_questions WHERE user_id = $1`, userID).Scan(&n)
	return n, err
}

func insertQuestion(ctx context.Context, db querier, userID string, orgID *string, in SaveInput, fp string) (Question, error) {
	q, err := scanQuestion(db.QueryRow(ctx, `INSERT INTO iq_questions (user_id, org_id, topic, title, fp, answer, takeaways, importance)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING `+qCols,
		userID, orgID, in.Topic, in.Title, fp, in.Answer, in.Takeaways, in.Importance))
	if err != nil {
		return Question{}, fmt.Errorf("qbank: insert question: %w", err)
	}
	return q, nil
}

func mergeInto(ctx context.Context, db querier, userID, id string, in SaveInput) (Question, error) {
	q, err := scanQuestion(db.QueryRow(ctx, `UPDATE iq_questions SET
		answer = CASE WHEN answer = '' THEN $3::text ELSE answer END,
		takeaways = ARRAY(SELECT DISTINCT unnest(takeaways || $4::text[])),
		importance = CASE WHEN array_position(ARRAY['low','medium','high','critical'], $5::text) > `+importanceRank+`
		                  THEN $5 ELSE importance END,
		updated_at = now()
		WHERE id = $1 AND user_id = $2 RETURNING `+qCols, id, userID, in.Answer, in.Takeaways, in.Importance))
	if err != nil {
		return Question{}, fmt.Errorf("qbank: merge question: %w", err)
	}
	return q, nil
}

func (r *Repo) Get(ctx context.Context, userID, id string) (Question, error) {
	q, err := scanQuestion(r.pool.QueryRow(ctx, `SELECT `+qCols+` FROM iq_questions WHERE id = $1 AND user_id = $2`, id, userID))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Question{}, fmt.Errorf("qbank: get: %w", err)
	}
	return q, err
}

type ListFilter struct {
	Topic, Status, Importance, Query string
	Starred                          bool
	Limit, Offset                    int
}

func (r *Repo) List(ctx context.Context, userID string, f ListFilter) ([]Question, error) {
	where := []string{"user_id = $1"}
	args := []any{userID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if f.Topic != "" {
		add("topic = ?", f.Topic)
	}
	if f.Status != "" {
		add("status = ?", f.Status)
	}
	if f.Importance != "" {
		add("importance = ?", f.Importance)
	}
	if f.Starred {
		where = append(where, "starred")
	}
	if f.Query != "" {
		add("(title ILIKE '%' || ? || '%' OR topic ILIKE '%' || ? || '%')", f.Query)
	}
	args = append(args, f.Limit, f.Offset)
	sql := `SELECT ` + qCols + ` FROM iq_questions WHERE ` + strings.Join(where, " AND ") +
		fmt.Sprintf(` ORDER BY %s DESC, updated_at DESC, id LIMIT $%d OFFSET $%d`, importanceRank, len(args)-1, len(args))
	qs, err := collectQuestions(r.pool.Query(ctx, sql, args...))
	if err != nil {
		return nil, fmt.Errorf("qbank: list: %w", err)
	}
	return qs, nil
}

func (r *Repo) Topics(ctx context.Context, userID string) ([]TopicStat, error) {
	rows, err := r.pool.Query(ctx, `SELECT topic, count(*), count(*) FILTER (WHERE attempt_count > 0),
		count(*) FILTER (WHERE status = 'needs_revision'), round(avg(mastery))::int
		FROM iq_questions WHERE user_id = $1 GROUP BY topic ORDER BY count(*) DESC, topic`, userID)
	if err != nil {
		return nil, fmt.Errorf("qbank: topics: %w", err)
	}
	defer rows.Close()
	out := []TopicStat{}
	for rows.Next() {
		var t TopicStat
		if err := rows.Scan(&t.Topic, &t.Total, &t.Attempted, &t.NeedsRevision, &t.Mastery); err != nil {
			return nil, fmt.Errorf("qbank: scan topic: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) Counts(ctx context.Context, userID string) (o Overview, err error) {
	err = r.pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE created_at > now() - interval '7 days'),
		count(*) FILTER (WHERE attempt_count > 0), count(*) FILTER (WHERE status = 'needs_revision'),
		COALESCE(round(avg(mastery))::int, 0)
		FROM iq_questions WHERE user_id = $1`, userID).
		Scan(&o.Total, &o.AddedThisWeek, &o.Attempted, &o.NeedsRevision, &o.Readiness)
	if err != nil {
		return Overview{}, fmt.Errorf("qbank: counts: %w", err)
	}
	return o, nil
}

func (r *Repo) Priority(ctx context.Context, userID string, limit int) ([]Question, error) {
	qs, err := collectQuestions(r.pool.Query(ctx, `SELECT `+qCols+` FROM iq_questions
		WHERE user_id = $1 AND status <> 'mastered'
		ORDER BY `+importanceRank+` DESC, mastery, attempt_count DESC LIMIT $2`, userID, limit))
	if err != nil {
		return nil, fmt.Errorf("qbank: priority: %w", err)
	}
	return qs, nil
}

func (r *Repo) Related(ctx context.Context, userID string, q Question, limit int) ([]Question, error) {
	qs, err := collectQuestions(r.pool.Query(ctx, `SELECT `+qCols+` FROM iq_questions
		WHERE user_id = $1 AND id <> $2 AND (topic = $3 OR title % $4)
		ORDER BY similarity(title, $4) DESC LIMIT $5`, userID, q.ID, q.Topic, q.Title, limit))
	if err != nil {
		return nil, fmt.Errorf("qbank: related: %w", err)
	}
	return qs, nil
}

type Patch struct {
	Topic, Title, Answer, Importance, Notes *string
	Takeaways                               *[]string
	Starred                                 *bool
}

func (r *Repo) Update(ctx context.Context, userID, id string, p Patch, fp *string) (Question, error) {
	q, err := scanQuestion(r.pool.QueryRow(ctx, `UPDATE iq_questions SET
		topic = COALESCE($3, topic), title = COALESCE($4, title), fp = COALESCE($5, fp),
		answer = COALESCE($6, answer), takeaways = COALESCE($7, takeaways), importance = COALESCE($8, importance),
		notes = COALESCE($9, notes), starred = COALESCE($10, starred), updated_at = now()
		WHERE id = $1 AND user_id = $2 RETURNING `+qCols,
		id, userID, p.Topic, p.Title, fp, p.Answer, p.Takeaways, p.Importance, p.Notes, p.Starred))
	if err != nil {
		if isUnique(err) {
			return Question{}, ErrDuplicateTitle
		}
		if !errors.Is(err, ErrNotFound) {
			err = fmt.Errorf("qbank: update: %w", err)
		}
		return Question{}, err
	}
	return q, nil
}

func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM iq_questions WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("qbank: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func (r *Repo) Attempts(ctx context.Context, userID, questionID string, limit int) ([]Attempt, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, answer, code, score, feedback, gaps, source, created_at
		FROM iq_attempts WHERE question_id = $1 AND user_id = $2 ORDER BY created_at DESC LIMIT $3`, questionID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("qbank: attempts: %w", err)
	}
	defer rows.Close()
	out := []Attempt{}
	for rows.Next() {
		var a Attempt
		if err := rows.Scan(&a.ID, &a.Answer, &a.Code, &a.Score, &a.Feedback, &a.Gaps, &a.Source, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("qbank: scan attempt: %w", err)
		}
		if a.Gaps == nil {
			a.Gaps = []string{}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repo) AddAttempt(ctx context.Context, userID, questionID string, a Attempt, idemKey *string) (q Question, duplicate bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Question{}, false, fmt.Errorf("qbank: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	err = tx.QueryRow(ctx, `INSERT INTO iq_attempts (question_id, user_id, answer, code, score, feedback, gaps, source, idem_key)
		SELECT id, user_id, $3::text, $4::text, $5::smallint, $6::text, $7::text[], $8::text, $9::text FROM iq_questions WHERE id = $1 AND user_id = $2
		ON CONFLICT (user_id, idem_key) WHERE idem_key IS NOT NULL DO NOTHING RETURNING id`,
		questionID, userID, a.Answer, a.Code, a.Score, a.Feedback, a.Gaps, a.Source, idemKey).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		q, err = r.Get(ctx, userID, questionID)
		return q, err == nil, err
	}
	if err != nil {
		return Question{}, false, fmt.Errorf("qbank: insert attempt: %w", err)
	}
	q, err = scanQuestion(tx.QueryRow(ctx, `WITH recent AS (
			SELECT score, created_at FROM iq_attempts WHERE question_id = $1 ORDER BY created_at DESC, id DESC LIMIT 3)
		UPDATE iq_questions SET
			attempt_count = (SELECT count(*) FROM iq_attempts WHERE question_id = $1),
			last_attempt_at = now(),
			mastery = (SELECT round(avg(score))::int FROM recent),
			status = CASE WHEN $2::int >= $3::int THEN 'mastered' WHEN $2::int < $4::int THEN 'needs_revision' ELSE 'in_progress' END,
			updated_at = now()
		WHERE id = $1 RETURNING `+qCols, questionID, a.Score, masteredScore, revisionScore))
	if err != nil {
		return Question{}, false, fmt.Errorf("qbank: refresh question: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Question{}, false, fmt.Errorf("qbank: commit: %w", err)
	}
	return q, false, nil
}

func (r *Repo) CountAnalysesToday(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM iq_jd_analyses WHERE user_id = $1 AND created_at > now() - interval '1 day'`,
		userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("qbank: count analyses: %w", err)
	}
	return n, nil
}

func (r *Repo) ListAnalyses(ctx context.Context, userID string, limit int) ([]Analysis, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, company, created_at FROM iq_jd_analyses
		WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("qbank: list analyses: %w", err)
	}
	defer rows.Close()
	out := []Analysis{}
	for rows.Next() {
		var a Analysis
		if err := rows.Scan(&a.ID, &a.Title, &a.Company, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("qbank: scan analysis: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repo) GetAnalysis(ctx context.Context, userID, id string) (Analysis, []LinkedQuestion, error) {
	var a Analysis
	err := r.pool.QueryRow(ctx, `SELECT id, title, company, jd_text, created_at FROM iq_jd_analyses WHERE id = $1 AND user_id = $2`,
		id, userID).Scan(&a.ID, &a.Title, &a.Company, &a.JDText, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Analysis{}, nil, ErrNotFound
	}
	if err != nil {
		return Analysis{}, nil, fmt.Errorf("qbank: get analysis: %w", err)
	}
	rows, err := r.pool.Query(ctx, `SELECT l.kind, `+prefixed("q.", qCols)+` FROM iq_jd_questions l
		JOIN iq_questions q ON q.id = l.question_id
		WHERE l.analysis_id = $1 ORDER BY array_position(ARRAY['low','medium','high','critical'], q.importance) DESC, q.mastery`, id)
	if err != nil {
		return Analysis{}, nil, fmt.Errorf("qbank: analysis questions: %w", err)
	}
	defer rows.Close()
	out := []LinkedQuestion{}
	for rows.Next() {
		var lq LinkedQuestion
		q := &lq.Question
		if err := rows.Scan(&lq.Kind, &q.ID, &q.Topic, &q.Title, &q.Answer, &q.Takeaways, &q.Importance, &q.Status, &q.Mastery,
			&q.AttemptCount, &q.LastAttemptAt, &q.Starred, &q.Notes, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return Analysis{}, nil, fmt.Errorf("qbank: scan analysis question: %w", err)
		}
		if q.Takeaways == nil {
			q.Takeaways = []string{}
		}
		out = append(out, lq)
	}
	return a, out, rows.Err()
}

func prefixed(p, cols string) string {
	parts := strings.Split(cols, ",")
	for i, c := range parts {
		parts[i] = p + strings.TrimSpace(c)
	}
	return strings.Join(parts, ", ")
}
