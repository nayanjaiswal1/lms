package captures

import (
	"context"
	"errors"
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

var ErrNotFound = errors.New("captures: not found")

const captureMatchThreshold = 0.3

const similarMatchesLimit = 5

const captureColumns = `id, user_id, type, storage_key, source_url, status, extracted_text,
	kind, category, subcategory, title, content, journal_entry_id, srs_card_id,
	error_message, created_at, processed_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanCapture(row scanner) (Capture, error) {
	var c Capture
	err := row.Scan(
		&c.ID, &c.UserID, &c.Type, &c.StorageKey, &c.SourceURL, &c.Status, &c.ExtractedText,
		&c.Kind, &c.Category, &c.Subcategory, &c.Title, &c.Content, &c.JournalEntryID, &c.SRSCardID,
		&c.ErrorMessage, &c.CreatedAt, &c.ProcessedAt,
	)
	if err != nil {
		return Capture{}, fmt.Errorf("captures.scanCapture: %w", err)
	}
	return c, nil
}

func (r *Repo) CreateUploadCapture(ctx context.Context, userID, captureType, storageKey string, sizeBytes int64) (Capture, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO captures (user_id, type, storage_key, status, size_bytes)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+captureColumns,
		userID, captureType, storageKey, StatusPending, sizeBytes,
	)
	c, err := scanCapture(row)
	if err != nil {
		return Capture{}, fmt.Errorf("captures: create upload capture: %w", err)
	}
	return c, nil
}

func (r *Repo) StoredBytes(ctx context.Context, userID string) (int64, error) {
	var n int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(size_bytes), 0) FROM captures WHERE user_id = $1 AND storage_key IS NOT NULL`,
		userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("captures: stored bytes: %w", err)
	}
	return n, nil
}

func (r *Repo) CreateLinkCapture(ctx context.Context, userID, url string) (Capture, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO captures (user_id, type, source_url, status)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+captureColumns,
		userID, TypeLink, url, StatusPending,
	)
	c, err := scanCapture(row)
	if err != nil {
		return Capture{}, fmt.Errorf("captures: create link capture: %w", err)
	}
	return c, nil
}

func (r *Repo) CreateHTMLCapture(ctx context.Context, userID, extractedText string) (Capture, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO captures (user_id, type, extracted_text, status)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+captureColumns,
		userID, TypeHTML, extractedText, StatusPending,
	)
	c, err := scanCapture(row)
	if err != nil {
		return Capture{}, fmt.Errorf("captures: create html capture: %w", err)
	}
	return c, nil
}

func (r *Repo) GetCapture(ctx context.Context, userID, id string) (Capture, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+captureColumns+` FROM captures WHERE id = $1 AND user_id = $2`, id, userID)
	c, err := scanCapture(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Capture{}, ErrNotFound
		}
		return Capture{}, fmt.Errorf("captures: get capture: %w", err)
	}
	return c, nil
}

func (r *Repo) GetCaptureByID(ctx context.Context, id string) (Capture, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+captureColumns+` FROM captures WHERE id = $1`, id)
	c, err := scanCapture(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Capture{}, ErrNotFound
		}
		return Capture{}, fmt.Errorf("captures: get capture by id: %w", err)
	}
	return c, nil
}

func (r *Repo) ListCaptures(ctx context.Context, userID string, filter ListFilter) ([]Capture, error) {
	query := `SELECT ` + captureColumns + ` FROM captures WHERE user_id = $1`
	args := []any{userID}
	if filter.Status != "" {
		args = append(args, filter.Status)
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}
	limit := filter.Limit
	if limit <= 0 || limit > MaxListLimit {
		limit = DefaultListLimit
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("captures: list captures: %w", err)
	}
	defer rows.Close()

	out := []Capture{}
	for rows.Next() {
		c, err := scanCapture(rows)
		if err != nil {
			return nil, fmt.Errorf("captures: scan capture: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) MarkProcessing(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE captures SET status = $2, claimed_at = now() WHERE id = $1 AND status IN ($3, $4)`,
		id, StatusProcessing, StatusPending, StatusFailed,
	)
	if err != nil {
		return false, fmt.Errorf("captures: mark processing: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repo) MarkReady(ctx context.Context, id, extractedText string, s StructuredSuggestion) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE captures
		 SET status = $2, extracted_text = $3, kind = $4, category = $5, subcategory = $6,
		     title = $7, content = $8, processed_at = now()
		 WHERE id = $1`,
		id, StatusReady, extractedText, s.Kind, nullIfEmpty(s.Category), nullIfEmpty(s.Subcategory), s.Title, s.Content,
	)
	if err != nil {
		return fmt.Errorf("captures: mark ready: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) MarkFailed(ctx context.Context, id, errMessage string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE captures SET status = $2, error_message = $3, processed_at = now() WHERE id = $1`,
		id, StatusFailed, errMessage,
	)
	if err != nil {
		return fmt.Errorf("captures: mark failed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) LinkPromoted(ctx context.Context, userID, id, journalEntryID, srsCardID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE captures SET status = $3, journal_entry_id = NULLIF($4, '')::uuid, srs_card_id = NULLIF($5, '')::uuid
		 WHERE id = $1 AND user_id = $2`,
		id, userID, StatusPromoted, journalEntryID, srsCardID,
	)
	if err != nil {
		return fmt.Errorf("captures: link promoted: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Dismiss(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE captures SET status = $3, storage_key = NULL WHERE id = $1 AND user_id = $2`,
		id, userID, StatusDismissed,
	)
	if err != nil {
		return fmt.Errorf("captures: dismiss: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) FindSimilarQuestionCards(ctx context.Context, userID, front string) ([]SimilarMatch, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, front FROM srs_items
		 WHERE user_id = $1 AND source_type = 'capture' AND similarity(front, $2) > $3
		 ORDER BY similarity(front, $2) DESC LIMIT $4`,
		userID, front, captureMatchThreshold, similarMatchesLimit,
	)
	if err != nil {
		return nil, fmt.Errorf("captures: find similar question cards: %w", err)
	}
	defer rows.Close()

	out := []SimilarMatch{}
	for rows.Next() {
		var m SimilarMatch
		if err := rows.Scan(&m.ID, &m.Title); err != nil {
			return nil, fmt.Errorf("captures: scan similar card: %w", err)
		}
		m.Type = "srs_card"
		out = append(out, m)
	}
	return out, rows.Err()
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
