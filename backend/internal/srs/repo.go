package srs

import (
	"context"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/usertz"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool

	OnReview func(ctx context.Context, userID, cardID string, quality int)
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var ErrNotFound = errors.New("srs: not found")

const cardSelect = `SELECT c.id, c.user_id, c.question_id, c.annotation_id, c.front, c.back, c.source_type,
        c.interval_days, c.repetitions, c.ease_factor,
        to_char(c.due_at, 'YYYY-MM-DD'), c.last_reviewed_at, c.created_at, lapses.n
 FROM srs_items c
 CROSS JOIN LATERAL (
   SELECT count(*)::int AS n FROM completions v
    WHERE v.user_id = c.user_id AND v.subject_type = 'srs_item' AND v.subject_id = c.id::text
      AND (v.metadata->>'quality')::int <= 1
 ) lapses`

const lapseWeight = 3

const (
	strugglingMinLapses = 4

	strugglingLimit = 5
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCard(row rowScanner) (Card, error) {
	var c Card
	err := row.Scan(
		&c.ID, &c.UserID, &c.QuestionID, &c.AnnotationID, &c.Front, &c.Back, &c.SourceType,
		&c.IntervalDays, &c.Repetitions, &c.EaseFactor,
		&c.DueDate, &c.LastReviewedAt, &c.CreatedAt, &c.Lapses,
	)
	return c, err
}

func collectCards(rows pgx.Rows) ([]Card, error) {
	defer rows.Close()
	out := []Card{}
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, fmt.Errorf("srs: scan card: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) GetDueCards(ctx context.Context, userID string) ([]Card, error) {
	today, err := usertz.Today(ctx, r.pool, userID)
	if err != nil {
		return nil, fmt.Errorf("srs: get due cards: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		cardSelect+`
		 WHERE c.user_id = $1 AND c.subject_type = 'card' AND c.due_at::date <= $3::date
		 ORDER BY ($3::date - c.due_at::date) + $2 * lapses.n DESC, c.ease_factor ASC`,
		userID, lapseWeight, today)
	if err != nil {
		return nil, fmt.Errorf("srs: get due cards: %w", err)
	}
	return collectCards(rows)
}

func (r *Repo) GetStrugglingCards(ctx context.Context, userID string) ([]Card, error) {
	rows, err := r.pool.Query(ctx,
		cardSelect+`
		 WHERE c.user_id = $1 AND c.subject_type = 'card' AND lapses.n >= $2
		 ORDER BY lapses.n DESC, c.ease_factor ASC
		 LIMIT $3`, userID, strugglingMinLapses, strugglingLimit)
	if err != nil {
		return nil, fmt.Errorf("srs: get struggling cards: %w", err)
	}
	return collectCards(rows)
}

const dueBySourceWhere = ` WHERE c.user_id = $1 AND c.subject_type = 'card' AND c.source_type = $2 AND c.due_at::date <= $3::date`

func (r *Repo) GetDueCardsBySource(ctx context.Context, userID, sourceType string, limit, offset int) ([]Card, int, error) {
	today, err := usertz.Today(ctx, r.pool, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("srs: get due cards by source: %w", err)
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM srs_items c`+dueBySourceWhere, userID, sourceType, today).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("srs: count due cards by source: %w", err)
	}
	if offset >= total || limit <= 0 {
		return []Card{}, total, nil
	}
	rows, err := r.pool.Query(ctx,
		cardSelect+dueBySourceWhere+`
		 ORDER BY c.due_at, c.id
		 LIMIT $4 OFFSET $5`, userID, sourceType, today, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("srs: get due cards by source: %w", err)
	}
	cards, err := collectCards(rows)
	return cards, total, err
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const insertCardSQL = `WITH ins AS (
	   INSERT INTO srs_items (user_id, question_id, annotation_id, front, back, source_type)
	   VALUES ($1, $2, $3, $4, $5, $6)
	   RETURNING *
	 )
	 SELECT c.id, c.user_id, c.question_id, c.annotation_id, c.front, c.back, c.source_type,
	        c.interval_days, c.repetitions, c.ease_factor,
	        to_char(c.due_at, 'YYYY-MM-DD'), c.last_reviewed_at, c.created_at, 0
	 FROM ins c`

func insertCard(ctx context.Context, q rowQuerier, userID string, req CreateCardRequest) (Card, error) {
	c, err := scanCard(q.QueryRow(ctx, insertCardSQL,
		userID, req.QuestionID, req.AnnotationID, req.Front, req.Back, req.SourceType))
	if err != nil {
		return Card{}, fmt.Errorf("srs: create card: %w", err)
	}
	return c, nil
}

func (r *Repo) CreateCard(ctx context.Context, userID string, req CreateCardRequest) (Card, error) {
	return insertCard(ctx, r.pool, userID, req)
}

func CreateCardTx(ctx context.Context, tx pgx.Tx, userID string, req CreateCardRequest) (Card, error) {
	return insertCard(ctx, tx, userID, req)
}

func CreateCardsTx(ctx context.Context, tx pgx.Tx, userID string, reqs []CreateCardRequest) ([]Card, error) {
	batch := &pgx.Batch{}
	for _, req := range reqs {
		batch.Queue(insertCardSQL, userID, req.QuestionID, req.AnnotationID, req.Front, req.Back, req.SourceType)
	}
	br := tx.SendBatch(ctx, batch)
	cards := make([]Card, 0, len(reqs))
	for range reqs {
		c, err := scanCard(br.QueryRow())
		if err != nil {
			_ = br.Close()
			return nil, fmt.Errorf("srs: create cards: %w", err)
		}
		cards = append(cards, c)
	}
	if err := br.Close(); err != nil {
		return nil, fmt.Errorf("srs: create cards: %w", err)
	}
	return cards, nil
}

func DeleteUnreviewedByAnnotationTx(ctx context.Context, tx pgx.Tx, annotationID string) error {
	if _, err := tx.Exec(ctx,
		`DELETE FROM srs_items c
		 WHERE c.annotation_id = $1
		   AND NOT EXISTS (SELECT 1 FROM completions v
		                    WHERE v.user_id = c.user_id AND v.subject_type = 'srs_item' AND v.subject_id = c.id::text)`,
		annotationID); err != nil {
		return fmt.Errorf("srs: delete unreviewed card: %w", err)
	}
	return nil
}

func (r *Repo) UpdateCardAfterReview(ctx context.Context, cardID string, newInterval, newReps int, newEF float64, nextDue, today string, quality int, attempt Attempt) error {
	tag, err := r.pool.Exec(ctx,
		`WITH upd AS (
		   UPDATE srs_items
		      SET interval_days    = $2,
		          repetitions      = $3,
		          ease_factor      = $4,
		          due_at           = $5::date,
		          last_reviewed_at = now()
		    WHERE id = $1 AND subject_type = 'card'
		   RETURNING id, user_id
		 )
		 INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, metadata)
		 SELECT user_id, 'srs_item', id::text, $9::date,
		        jsonb_build_object('quality', $6::int, 'interval_days', $2::int, 'ease_factor', $4::float8,
		                   'mode', $7::text, 'answer', NULLIF($8::text, ''))
		   FROM upd`,
		cardID, newInterval, newReps, newEF, nextDue, quality, attempt.Mode, attempt.Answer, today)
	if err != nil {
		return fmt.Errorf("srs: update card after review: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) CardExists(ctx context.Context, userID, questionID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM srs_items
		   WHERE user_id = $1 AND question_id = $2
		 )`, userID, questionID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("srs: card exists: %w", err)
	}
	return exists, nil
}

func (r *Repo) GetCard(ctx context.Context, cardID, userID string) (Card, error) {
	c, err := scanCard(r.pool.QueryRow(ctx, cardSelect+` WHERE c.id = $1 AND c.user_id = $2 AND c.subject_type = 'card'`, cardID, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Card{}, ErrNotFound
		}
		return Card{}, fmt.Errorf("srs: get card: %w", err)
	}
	return c, nil
}

func MaybeCreateCard(ctx context.Context, pool *pgxpool.Pool, userID string, req CreateCardRequest) error {
	r := NewRepo(pool)
	if req.QuestionID != nil && *req.QuestionID != "" {
		exists, err := r.CardExists(ctx, userID, *req.QuestionID)
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
	}
	_, err := r.CreateCard(ctx, userID, req)
	return err
}

func (r *Repo) RecentFronts(ctx context.Context, userID string, limit int) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT front FROM srs_items WHERE user_id = $1 AND subject_type = 'card' ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("srs: recent fronts: %w", err)
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, fmt.Errorf("srs: scan recent front: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *Repo) CountBySourceSince(ctx context.Context, userID, sourceType string, since time.Time) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM srs_items WHERE user_id = $1 AND subject_type = 'card' AND source_type = $2 AND created_at >= $3`,
		userID, sourceType, since).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("srs: count by source: %w", err)
	}
	return n, nil
}

func (r *Repo) CreateCards(ctx context.Context, userID string, cards []CreateCardRequest) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("srs: create cards: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	for _, c := range cards {
		if _, err := tx.Exec(ctx,
			`INSERT INTO srs_items (user_id, question_id, annotation_id, front, back, source_type)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			userID, c.QuestionID, c.AnnotationID, c.Front, c.Back, c.SourceType,
		); err != nil {
			return fmt.Errorf("srs: create cards: insert: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("srs: create cards: commit: %w", err)
	}
	return nil
}
