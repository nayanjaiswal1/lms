package qbank

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/topics"
)

var ErrNotFound = errors.New("qbank: not found")

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

const pointsFrom = ` FROM user_concept_state s
	LEFT JOIN learning_questions q ON q.user_id = s.user_id AND q.concept_key = s.concept_key AND q.point_key = s.point_key
	LEFT JOIN srs_items i ON i.user_id = s.user_id AND i.subject_type = 'point' AND i.subject_id = s.concept_key || '/' || s.point_key`

const createdAt = `LEAST(COALESCE(q.created_at, s.updated_at), s.last_seen_at)`

var qSelect = `SELECT COALESCE(q.id::text, ''), s.concept_key, s.cluster_key, s.point_key, COALESCE(q.title, s.label),
	COALESCE(q.answer, ''), COALESCE(q.takeaways, '{}'), COALESCE(q.importance, 'medium'),
	s.status, s.level, s.hits + s.misses, s.last_seen_at, i.due_at, COALESCE(q.starred, false), ` + topics.QuestionNoteSQL("q") + `,
	` + createdAt + `, COALESCE(q.updated_at, s.updated_at)` + pointsFrom

const (
	importanceRank = `array_position(ARRAY['low','medium','high','critical'], COALESCE(q.importance, 'medium'))`
	weakCond       = `s.status IN ('gap','stuck')`
	dueCond        = `(i.due_at IS NOT NULL AND i.due_at <= now() AND s.status <> 'suppressed')`
	masteredCond   = `s.status IN ('mastered','known')`
	visibleCond    = `s.status <> 'suppressed'`
	attemptedCond  = `s.hits + s.misses > 0`
)

var pointPct = `CASE WHEN ` + masteredCond + ` THEN 100 ELSE s.level * 100.0 / ` + strconv.Itoa(knowledge.LevelMax) + ` END`

var stateCond = map[string]string{
	StateNew:      `s.status = 'new'`,
	StateLearning: `s.status IN ('learning','taught','fixed')`,
	StateWeak:     weakCond,
	StateDue:      dueCond,
	StateMastered: masteredCond,
	StateHidden:   `s.status = 'suppressed'`,
}

func Mastery(status knowledge.Status, level int) int {
	if status == knowledge.StatusMastered || status == knowledge.StatusKnown {
		return 100
	}
	return min(100, max(0, level*100/knowledge.LevelMax))
}

func scanQuestion(row pgx.Row) (Question, error) {
	var q Question
	var status string
	err := row.Scan(&q.ID, &q.Concept, &q.Subject, &q.PointKey, &q.Title, &q.Answer, &q.Takeaways, &q.Importance,
		&status, &q.Level, &q.AttemptCount, &q.LastSeenAt, &q.DueAt, &q.Starred, &q.Notes, &q.CreatedAt, &q.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Question{}, ErrNotFound
	}
	if err != nil {
		return Question{}, err
	}
	q.Status = knowledge.Status(status)
	q.Mastery = Mastery(q.Status, q.Level)
	if q.Takeaways == nil {
		q.Takeaways = []string{}
	}
	return q, nil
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

func get(ctx context.Context, db querier, userID, id string) (Question, error) {
	q, err := scanQuestion(db.QueryRow(ctx, qSelect+` WHERE q.id = $1 AND q.user_id = $2`, id, userID))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Question{}, fmt.Errorf("qbank: get: %w", err)
	}
	return q, err
}

func (r *Repo) Get(ctx context.Context, userID, id string) (Question, error) {
	return get(ctx, r.pool, userID, id)
}

const similarTitle = 0.6

func findMatch(ctx context.Context, db querier, userID, fp, title string) (string, error) {
	var id string
	err := db.QueryRow(ctx, `SELECT id FROM learning_questions
		WHERE user_id = $1 AND (fp = $2 OR (title % $3 AND similarity(title, $3) >= $4))
		ORDER BY fp = $2 DESC, similarity(title, $3) DESC LIMIT 1`, userID, fp, title, similarTitle).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("qbank: find match: %w", err)
	}
	return id, nil
}

func countQuestions(ctx context.Context, db querier, userID string) (int, error) {
	var n int
	err := db.QueryRow(ctx, `SELECT count(*) FROM learning_questions WHERE user_id = $1`, userID).Scan(&n)
	return n, err
}

func insertQuestion(ctx context.Context, db querier, userID string, orgID *string, concept, point, fp string, in SaveInput) (string, error) {
	var id string
	err := db.QueryRow(ctx, `INSERT INTO learning_questions (user_id, org_id, concept_key, point_key, title, fp, answer, takeaways, importance, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, LEAST(now(), (SELECT min(occurred_at) FROM concept_attempts
		        WHERE user_id = $1 AND concept_key = $3 AND point_key = $4 AND voided_at IS NULL))) RETURNING id`,
		userID, orgID, concept, point, in.Title, fp, in.Answer, in.Takeaways, in.Importance).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("qbank: insert question: %w", err)
	}
	return id, nil
}

func mergeInto(ctx context.Context, db querier, userID, id string, in SaveInput) error {
	tag, err := db.Exec(ctx, `UPDATE learning_questions q SET
		answer = CASE WHEN answer = '' THEN $3::text ELSE answer END,
		takeaways = ARRAY(SELECT DISTINCT unnest(takeaways || $4::text[])),
		importance = CASE WHEN array_position(ARRAY['low','medium','high','critical'], $5::text) > `+importanceRank+`
		                  THEN $5 ELSE importance END,
		updated_at = now()
		WHERE id = $1 AND user_id = $2`, id, userID, in.Answer, in.Takeaways, in.Importance)
	if err != nil {
		return fmt.Errorf("qbank: merge question: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type ListFilter struct {
	Topic, Subject, State, Importance, Query string
	Starred                                  bool
	Limit, Offset                            int
}

func (r *Repo) List(ctx context.Context, userID string, f ListFilter) ([]Question, error) {
	where := []string{"s.user_id = $1"}
	args := []any{userID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if f.Topic != "" {
		add("lower(s.concept_key) = lower(?)", f.Topic)
	}
	if f.Subject != "" {
		add("lower(s.cluster_key) = lower(?)", f.Subject)
	}
	if c, ok := stateCond[f.State]; ok {
		where = append(where, c)
	}
	if f.State != StateHidden {
		where = append(where, visibleCond)
	}
	if f.Importance != "" {
		add("q.importance = ?", f.Importance)
	}
	if f.Starred {
		where = append(where, "q.starred")
	}
	if f.Query != "" {
		add("(COALESCE(q.title, s.label) ILIKE '%' || ? || '%' OR s.concept_key ILIKE '%' || ? || '%')", f.Query)
	}
	args = append(args, f.Limit, f.Offset)
	sql := qSelect + ` WHERE ` + strings.Join(where, " AND ") +
		fmt.Sprintf(` ORDER BY %s DESC, %s DESC, s.updated_at DESC, s.concept_key, s.point_key, q.id LIMIT $%d OFFSET $%d`, importanceRank, weakCond, len(args)-1, len(args))
	qs, err := collectQuestions(r.pool.Query(ctx, sql, args...))
	if err != nil {
		return nil, fmt.Errorf("qbank: list: %w", err)
	}
	return qs, nil
}

func (r *Repo) Topics(ctx context.Context, userID string) ([]TopicStat, error) {
	rows, err := r.pool.Query(ctx, `SELECT s.concept_key, min(s.cluster_key), count(*),
		count(*) FILTER (WHERE `+attemptedCond+`), count(*) FILTER (WHERE `+weakCond+`), count(*) FILTER (WHERE `+dueCond+`),
		round(avg(`+pointPct+`))::int`+pointsFrom+`
		WHERE s.user_id = $1 AND `+visibleCond+` GROUP BY s.concept_key ORDER BY count(*) DESC, s.concept_key`, userID)
	if err != nil {
		return nil, fmt.Errorf("qbank: topics: %w", err)
	}
	defer rows.Close()
	out := []TopicStat{}
	for rows.Next() {
		var t TopicStat
		if err := rows.Scan(&t.Concept, &t.Subject, &t.Total, &t.Attempted, &t.Weak, &t.Due, &t.Mastery); err != nil {
			return nil, fmt.Errorf("qbank: scan topic: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) Counts(ctx context.Context, userID string) (o Overview, err error) {
	err = r.pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE q.id IS NOT NULL AND `+createdAt+` > now() - interval '7 days'),
		count(*) FILTER (WHERE `+attemptedCond+`), count(*) FILTER (WHERE `+weakCond+`),
		count(*) FILTER (WHERE `+dueCond+`), count(*) FILTER (WHERE `+masteredCond+`),
		COALESCE(round(avg(`+pointPct+`))::int, 0)`+pointsFrom+`
		WHERE s.user_id = $1 AND `+visibleCond, userID).
		Scan(&o.Total, &o.AddedThisWeek, &o.Attempted, &o.Weak, &o.Due, &o.Mastered, &o.Readiness)
	if err != nil {
		return Overview{}, fmt.Errorf("qbank: counts: %w", err)
	}
	return o, nil
}

func (r *Repo) Priority(ctx context.Context, userID string, limit int) ([]Question, error) {
	qs, err := collectQuestions(r.pool.Query(ctx, qSelect+`
		WHERE s.user_id = $1 AND NOT (`+masteredCond+`) AND `+visibleCond+`
		ORDER BY `+dueCond+` DESC, `+weakCond+` DESC, `+importanceRank+` DESC, s.level, s.updated_at DESC LIMIT $2`, userID, limit))
	if err != nil {
		return nil, fmt.Errorf("qbank: priority: %w", err)
	}
	return qs, nil
}

func (r *Repo) Related(ctx context.Context, userID string, q Question, limit int) ([]Question, error) {
	qs, err := collectQuestions(r.pool.Query(ctx, qSelect+`
		WHERE q.user_id = $1 AND q.id <> $2 AND (q.concept_key = $3 OR q.title % $4)
		ORDER BY similarity(q.title, $4) DESC LIMIT $5`, userID, q.ID, q.Concept, q.Title, limit))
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

func update(ctx context.Context, db querier, userID, id string, p Patch, fp, concept, point *string) error {
	tag, err := db.Exec(ctx, `UPDATE learning_questions SET
		concept_key = COALESCE($3, concept_key), point_key = COALESCE($4, point_key),
		title = COALESCE($5, title), fp = COALESCE($6, fp),
		answer = COALESCE($7, answer), takeaways = COALESCE($8, takeaways), importance = COALESCE($9, importance),
		starred = COALESCE($10, starred), updated_at = now()
		WHERE id = $1 AND user_id = $2`,
		id, userID, concept, point, p.Title, fp, p.Answer, p.Takeaways, p.Importance, p.Starred)
	if err != nil {
		if isUnique(err) {
			return ErrDuplicateTitle
		}
		return fmt.Errorf("qbank: update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if concept != nil {
		if _, err := db.Exec(ctx,
			`UPDATE concept_sections n SET concept_key = $3, updated_at = now()
			  WHERE n.user_id = $1 AND n.fingerprint = $2 AND n.concept_key <> $3
			    AND NOT EXISTS (SELECT 1 FROM concept_sections o WHERE o.user_id = $1 AND o.concept_key = $3 AND o.fingerprint = $2)`,
			userID, topics.QuestionNoteFP(id), *concept); err != nil {
			return fmt.Errorf("qbank: move note: %w", err)
		}
	}
	if p.Notes != nil {
		if err := topics.SaveQuestionNote(ctx, db, userID, id, *p.Notes); err != nil {
			return fmt.Errorf("qbank: save note: %w", err)
		}
	}
	return nil
}

func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM learning_questions WHERE id = $1 AND user_id = $2`, id, userID)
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
		FROM learning_question_attempts WHERE question_id = $1 AND user_id = $2 ORDER BY created_at DESC LIMIT $3`, questionID, userID, limit)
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

func insertAttempt(ctx context.Context, db querier, userID, questionID, conceptAttemptID string, a Attempt, idemKey *string) (Attempt, bool, error) {
	err := db.QueryRow(ctx, `INSERT INTO learning_question_attempts
		(question_id, user_id, concept_attempt_id, answer, code, score, feedback, gaps, source, idem_key)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id, idem_key) WHERE idem_key IS NOT NULL DO NOTHING RETURNING id, created_at`,
		questionID, userID, conceptAttemptID, a.Answer, a.Code, a.Score, a.Feedback, a.Gaps, a.Source, idemKey).Scan(&a.ID, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, true, nil
	}
	if err != nil {
		return Attempt{}, false, fmt.Errorf("qbank: insert attempt: %w", err)
	}
	return a, false, nil
}

func (r *Repo) CountAnalysesToday(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM learning_jd_analyses WHERE user_id = $1 AND created_at > $2`,
		userID, time.Now().Add(-24*time.Hour)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("qbank: count analyses: %w", err)
	}
	return n, nil
}

func (r *Repo) ListAnalyses(ctx context.Context, userID string, limit int) ([]Analysis, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, company, created_at FROM learning_jd_analyses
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
	err := r.pool.QueryRow(ctx, `SELECT id, title, company, jd_text, created_at FROM learning_jd_analyses WHERE id = $1 AND user_id = $2`,
		id, userID).Scan(&a.ID, &a.Title, &a.Company, &a.JDText, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Analysis{}, nil, ErrNotFound
	}
	if err != nil {
		return Analysis{}, nil, fmt.Errorf("qbank: get analysis: %w", err)
	}
	rows, err := r.pool.Query(ctx, `SELECT l.kind, x.* FROM learning_jd_questions l
		JOIN LATERAL (`+qSelect+` WHERE q.id = l.question_id) x ON true
		WHERE l.analysis_id = $1`, id)
	if err != nil {
		return Analysis{}, nil, fmt.Errorf("qbank: analysis questions: %w", err)
	}
	defer rows.Close()
	out := []LinkedQuestion{}
	for rows.Next() {
		var kind string
		q, err := scanQuestion(prefixRow{rows, &kind})
		if err != nil {
			return Analysis{}, nil, fmt.Errorf("qbank: scan analysis question: %w", err)
		}
		out = append(out, LinkedQuestion{Question: q, Kind: kind})
	}
	return a, out, rows.Err()
}

type prefixRow struct {
	rows pgx.Rows
	kind *string
}

func (p prefixRow) Scan(dest ...any) error { return p.rows.Scan(append([]any{p.kind}, dest...)...) }
