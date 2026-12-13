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

func ContentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func (r *Repo) GetOrCreateDiaryDay(ctx context.Context, userID, entryDate string) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO entries (user_id, entry_type, entry_date)
		 VALUES ($1, 'diary', $2::date)
		 ON CONFLICT (user_id, entry_date) WHERE entry_type = 'diary' DO NOTHING
		 RETURNING `+diaryColumns,
		userID, entryDate,
	)
	e, err := scanDiary(row)
	if err == nil {
		return e, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, fmt.Errorf("entries: get or create by date: insert: %w", err)
	}

	row = r.pool.QueryRow(ctx,
		`SELECT `+diaryColumns+` FROM entries WHERE entry_type = 'diary' AND user_id = $1 AND entry_date = $2::date`,
		userID, entryDate,
	)
	e, err = scanDiary(row)
	if err != nil {
		return Entry{}, fmt.Errorf("entries: get or create by date: select: %w", err)
	}
	return e, nil
}

func (r *Repo) GetDiaryDay(ctx context.Context, userID, entryDate string) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+diaryColumns+` FROM entries WHERE entry_type = 'diary' AND user_id = $1 AND entry_date = $2::date`,
		userID, entryDate,
	)
	e, err := scanDiary(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: get by date: %w", err)
	}
	return e, nil
}

func (r *Repo) UpdateDiaryContent(ctx context.Context, userID, id, content string) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE entries SET content = $3, updated_at = now()
		 WHERE id = $1 AND user_id = $2 AND entry_type = 'diary'
		 RETURNING `+diaryColumns,
		id, userID, content,
	)
	e, err := scanDiary(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: update content: %w", err)
	}
	return e, nil
}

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

func previewOf(content string) string {
	r := []rune(content)
	if len(r) <= previewLength {
		return content
	}
	return string(r[:previewLength]) + "…"
}

const diaryColumns = `id, user_id, entry_type, entry_date, content, ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at`

func scanDiary(row scanner) (Entry, error) {
	var e Entry
	var entryDate time.Time
	var aiRaw []byte
	var analyzedHash *string
	err := row.Scan(&e.ID, &e.UserID, &e.EntryType, &entryDate, &e.Content, &aiRaw, &analyzedHash, &e.AnalyzedAt, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return Entry{}, fmt.Errorf("entries.scanDiary: %w", err)
	}
	e.EntryDate = entryDate.Format("2006-01-02")
	e.Source = "entry"
	if analyzedHash != nil {
		e.AnalyzedHash = *analyzedHash
	}
	e.Highlights = []Highlight{}
	if len(aiRaw) > 0 {
		var a aiAnalysis
		if err := json.Unmarshal(aiRaw, &a); err == nil && a.Highlights != nil {
			e.Highlights = a.Highlights
		}
	}
	return e, nil
}
