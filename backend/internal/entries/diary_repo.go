package entries

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// WithTx runs fn inside a transaction, rolling back on error.
func (r *Repo) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("entries: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("entries: commit tx: %w", err)
	}
	return nil
}

// ContentHash is the dedup key used to skip re-analysis of unchanged
// content — sha256 is overkill for collision resistance here, but it's
// already an import-free stdlib call and the exact same "did this content
// change" hash used elsewhere in the codebase (e.g. idempotency keys).
func ContentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// GetOrCreateDiaryDay returns userID's entry for entryDate, creating an empty
// one if it doesn't exist yet. entryDate must already be "2006-01-02".
func (r *Repo) GetOrCreateDiaryDay(ctx context.Context, userID, entryDate string) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO entries (user_id, entry_type, entry_date)
		 VALUES ($1, 'diary', $2::date)
		 ON CONFLICT (user_id, entry_date) WHERE entry_type = 'diary' DO NOTHING
		 RETURNING `+entryColumns,
		userID, entryDate,
	)
	e, err := scanEntry(row)
	if err == nil {
		return e, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, fmt.Errorf("entries: get or create by date: insert: %w", err)
	}

	// The row already existed (ON CONFLICT DO NOTHING returned no row) — fetch it.
	row = r.pool.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM entries WHERE entry_type = 'diary' AND user_id = $1 AND entry_date = $2::date`,
		userID, entryDate,
	)
	e, err = scanEntry(row)
	if err != nil {
		return Entry{}, fmt.Errorf("entries: get or create by date: select: %w", err)
	}
	return e, nil
}

// GetDiaryDay returns userID's entry for entryDate, or ErrNotFound.
func (r *Repo) GetDiaryDay(ctx context.Context, userID, entryDate string) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM entries WHERE entry_type = 'diary' AND user_id = $1 AND entry_date = $2::date`,
		userID, entryDate,
	)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: get by date: %w", err)
	}
	return e, nil
}

// UpdateDiaryContent overwrites id's content. Ownership is enforced by the WHERE
// clause.
func (r *Repo) UpdateDiaryContent(ctx context.Context, userID, id, content string) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE entries SET content = $3, updated_at = now()
		 WHERE id = $1 AND user_id = $2 AND entry_type = 'diary'
		 RETURNING `+entryColumns,
		id, userID, content,
	)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: update content: %w", err)
	}
	return e, nil
}

// SaveAnalysis persists the resolved highlight list and the content hash
// they were computed from, and stamps analyzed_at — called by Service.Apply
// once habit/task mutations have already been applied.
func (r *Repo) SaveAnalysis(ctx context.Context, id string, highlights []Highlight, hash string) error {
	return saveAnalysis(ctx, r.pool, id, highlights, hash)
}

// SaveAnalysisTx is SaveAnalysis inside the caller's transaction.
func (r *Repo) SaveAnalysisTx(ctx context.Context, tx pgx.Tx, id string, highlights []Highlight, hash string) error {
	return saveAnalysis(ctx, tx, id, highlights, hash)
}

func saveAnalysis(ctx context.Context, db dbtx, id string, highlights []Highlight, hash string) error {
	if highlights == nil {
		highlights = []Highlight{}
	}
	raw, err := json.Marshal(aiAnalysis{Highlights: highlights})
	if err != nil {
		return fmt.Errorf("entries: marshal analysis: %w", err)
	}
	tag, err := db.Exec(ctx,
		`UPDATE entries SET ai_analysis = $2, analyzed_hash = $3, analyzed_at = now() WHERE id = $1 AND entry_type = 'diary'`,
		id, raw, hash,
	)
	if err != nil {
		return fmt.Errorf("entries: save analysis: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const diaryListLimit = 30
const diaryMaxListLimit = 100

// ListDiaryPreviews returns a page of userID's entry previews, newest day first,
// optionally narrowed to [from, to] and paginated by an entry_date cursor
// (the last page's oldest entry_date — strictly less-than, so a day with
// exactly one entry per user never repeats across pages).
func (r *Repo) ListDiaryPreviews(ctx context.Context, userID, from, to, cursor string, limit int) ([]EntryPreview, error) {
	if limit <= 0 || limit > diaryMaxListLimit {
		limit = diaryListLimit
	}
	query := `SELECT id, entry_date, content FROM entries WHERE entry_type = 'diary' AND user_id = $1`
	args := []any{userID}
	if from != "" {
		args = append(args, from)
		query += fmt.Sprintf(" AND entry_date >= $%d::date", len(args))
	}
	if to != "" {
		args = append(args, to)
		query += fmt.Sprintf(" AND entry_date <= $%d::date", len(args))
	}
	if cursor != "" {
		args = append(args, cursor)
		query += fmt.Sprintf(" AND entry_date < $%d::date", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY entry_date DESC LIMIT $%d", len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("entries: list entries: %w", err)
	}
	defer rows.Close()

	out := []EntryPreview{}
	for rows.Next() {
		var id, content string
		var entryDate time.Time
		if err := rows.Scan(&id, &entryDate, &content); err != nil {
			return nil, fmt.Errorf("entries: scan entry preview: %w", err)
		}
		out = append(out, EntryPreview{ID: id, EntryDate: entryDate.Format("2006-01-02"), Preview: previewOf(content)})
	}
	return out, rows.Err()
}

// previewOf truncates content to previewLength runes for the history list,
// so a long entry doesn't bloat the list payload.
func previewOf(content string) string {
	r := []rune(content)
	if len(r) <= previewLength {
		return content
	}
	return string(r[:previewLength]) + "…"
}
