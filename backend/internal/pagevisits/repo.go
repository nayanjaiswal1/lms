package pagevisits

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Record(ctx context.Context, orgID, userID string, visits []Visit) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("pagevisits: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	batch := &pgx.Batch{}
	for _, v := range visits {
		batch.Queue(
			`INSERT INTO user_page_visits (user_id, path, visit_count, last_visited_at)
			 VALUES ($1, $2, $3, now())
			 ON CONFLICT (user_id, path) DO UPDATE
			   SET visit_count = user_page_visits.visit_count + EXCLUDED.visit_count,
			       last_visited_at = now()`,
			userID, v.Path, v.Count)
	}
	for _, v := range visits {
		batch.Queue(`SELECT record_product_event($1, 'page.viewed', $2, $3)`, orgID, v.Path, v.Count)
	}
	batch.Queue(
		`INSERT INTO user_active_days (org_id, user_id, day) VALUES ($1, $2, (now() AT TIME ZONE 'UTC')::date)
		 ON CONFLICT DO NOTHING`, orgID, userID)
	batch.Queue(
		`DELETE FROM user_page_visits
		  WHERE user_id = $1
		    AND path NOT IN (SELECT path FROM user_page_visits WHERE user_id = $1 ORDER BY last_visited_at DESC LIMIT $2)`,
		userID, keepPerUser)
	res := tx.SendBatch(ctx, batch)
	for range batch.Len() {
		if _, err := res.Exec(); err != nil {
			_ = res.Close()
			return fmt.Errorf("pagevisits: record: %w", err)
		}
	}
	if err := res.Close(); err != nil {
		return fmt.Errorf("pagevisits: record: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("pagevisits: commit: %w", err)
	}
	return nil
}

func (r *Repo) paths(ctx context.Context, userID, orderBy string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT path FROM user_page_visits WHERE user_id = $1 ORDER BY `+orderBy+` LIMIT $2`, userID, listSize)
	if err != nil {
		return nil, fmt.Errorf("pagevisits: list: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("pagevisits: scan: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("pagevisits: rows: %w", err)
	}
	return out, nil
}

func (r *Repo) Lists(ctx context.Context, userID string) (Lists, error) {
	recent, err := r.paths(ctx, userID, "last_visited_at DESC")
	if err != nil {
		return Lists{}, err
	}
	frequent, err := r.paths(ctx, userID, "visit_count DESC, last_visited_at DESC")
	if err != nil {
		return Lists{}, err
	}
	return Lists{Recent: recent, Frequent: frequent}, nil
}
