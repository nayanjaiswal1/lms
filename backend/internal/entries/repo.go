package entries

import (
	"context"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/usertz"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/db"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var ErrNotFound = errors.New("entries: not found")

var ErrDuplicate = errors.New("entries: duplicate entry")

const journalMatchThreshold = 0.3

const similarEntriesLimit = 5

const entryColumns = `id, user_id, entry_date, subject, concept_key, title, body, path_id::text, created_at, updated_at`

const journalWhere = `source = 'journal'`

func qualified(cols string) string {
	return "s." + strings.ReplaceAll(cols, ", ", ", s.")
}

type dbtx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(row scanner) (Entry, error) {
	var e Entry
	var entryDate time.Time
	err := row.Scan(&e.ID, &e.UserID, &entryDate, &e.Category, &e.Subcategory, &e.Title, &e.Content, &e.PathID, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return Entry{}, fmt.Errorf("entries.scanEntry: %w", err)
	}
	e.EntryType = TypeJournal
	e.EntryDate = entryDate.Format("2006-01-02")
	e.Source = "entry"
	e.Highlights = []Highlight{}
	return e, nil
}

func (r *Repo) ListEntries(ctx context.Context, userID string, filter ListEntriesFilter) ([]Entry, error) {
	query := `SELECT ` + entryColumns + ` FROM concept_sections WHERE ` + journalWhere + ` AND user_id = $1`
	args := []any{userID}
	if filter.Category != "" {
		args = append(args, filter.Category)
		query += fmt.Sprintf(" AND subject = $%d", len(args))
	}
	if filter.Subcategory != "" {
		args = append(args, filter.Subcategory)
		query += fmt.Sprintf(" AND concept_key = $%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		query += fmt.Sprintf(" AND (title ILIKE $%d OR body ILIKE $%d)", len(args), len(args))
	}
	limit := filter.Limit
	if limit <= 0 || limit > MaxListLimit {
		limit = DefaultListLimit
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY entry_date DESC, created_at DESC LIMIT $%d", len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("entries: list entries: %w", err)
	}
	defer rows.Close()

	out := []Entry{}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("entries: scan entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) ListCategories(ctx context.Context, userID string) ([]CategoryNode, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT subject, concept_key FROM concept_sections
		 WHERE `+journalWhere+` AND user_id = $1 ORDER BY subject, concept_key`, userID)
	if err != nil {
		return nil, fmt.Errorf("entries: list categories: %w", err)
	}
	defer rows.Close()

	out := []CategoryNode{}
	for rows.Next() {
		var category, subcategory string
		if err := rows.Scan(&category, &subcategory); err != nil {
			return nil, fmt.Errorf("entries: scan category: %w", err)
		}
		if len(out) == 0 || out[len(out)-1].Category != category {
			out = append(out, CategoryNode{Category: category, Subcategories: []string{}})
		}
		out[len(out)-1].Subcategories = append(out[len(out)-1].Subcategories, subcategory)
	}
	return out, rows.Err()
}

func (r *Repo) GetEntry(ctx context.Context, userID, id string) (Entry, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+entryColumns+` FROM concept_sections WHERE id = $1 AND user_id = $2 AND `+journalWhere, id, userID)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: get entry: %w", err)
	}
	return e, nil
}

func (r *Repo) FindSimilarEntries(ctx context.Context, userID, title, excludeID string) ([]Entry, error) {
	query := `SELECT ` + entryColumns + ` FROM concept_sections
		WHERE ` + journalWhere + ` AND user_id = $1 AND similarity(title, $2) > $3`
	args := []any{userID, title, journalMatchThreshold}
	if excludeID != "" {
		args = append(args, excludeID)
		query += fmt.Sprintf(" AND id != $%d", len(args))
	}
	args = append(args, similarEntriesLimit)
	query += fmt.Sprintf(" ORDER BY similarity(title, $2) DESC LIMIT $%d", len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("entries: find similar entries: %w", err)
	}
	defer rows.Close()

	out := []Entry{}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("entries: scan similar entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

const similarPairsLimit = 500

func (r *Repo) CreateEntry(ctx context.Context, userID string, req CreateEntryRequest) (Entry, error) {
	return createEntry(ctx, r.pool, userID, req)
}

func (r *Repo) CreateEntryTx(ctx context.Context, tx pgx.Tx, userID string, req CreateEntryRequest) (Entry, error) {
	return createEntry(ctx, tx, userID, req)
}

func createEntry(ctx context.Context, db dbtx, userID string, req CreateEntryRequest) (Entry, error) {
	if req.EntryDate == nil {
		today, err := usertz.Today(ctx, db, userID)
		if err != nil {
			return Entry{}, fmt.Errorf("entries: create entry: %w", err)
		}
		req.EntryDate = &today
	}
	row := db.QueryRow(ctx,
		`INSERT INTO concept_sections (user_id, kind, source, entry_date, subject, concept_key, title, body, path_id, fingerprint, position)
		 SELECT $1, 'session', 'journal', $2::date, $3, $4, $5, $6, $7::uuid,
		        'j:' || $2::date::text || ':' || $3 || ':' || content_fingerprint($5 || E'\n' || $6),
		        (SELECT COALESCE(max(position) + 1, 0) FROM concept_sections WHERE user_id = $1 AND concept_key = $4)
		  WHERE $7::uuid IS NULL OR EXISTS (SELECT 1 FROM user_paths WHERE user_id = $1 AND path_id = $7::uuid)
		 ON CONFLICT DO NOTHING
		 RETURNING `+entryColumns,
		userID, req.EntryDate, req.Category, req.Subcategory, req.Title, req.Content, req.PathID,
	)
	e, err := scanEntry(row)
	if err == nil {
		return e, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, fmt.Errorf("entries: create entry: %w", err)
	}

	existing, err := scanEntry(db.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM concept_sections
		  WHERE `+journalWhere+` AND user_id = $1 AND concept_key = $4
		    AND fingerprint = 'j:' || $2::date::text || ':' || $3 || ':' || content_fingerprint($5 || E'\n' || $6)`,
		userID, req.EntryDate, req.Category, req.Subcategory, req.Title, req.Content))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: find existing entry: %w", err)
	}
	return existing, nil
}

func (r *Repo) FindPathDayEntry(ctx context.Context, userID, pathID, date string) (Entry, error) {
	e, err := scanEntry(r.pool.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM concept_sections
		  WHERE `+journalWhere+` AND user_id = $1 AND path_id = $2::uuid AND entry_date = $3::date
		  ORDER BY created_at DESC LIMIT 1`, userID, pathID, date))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: find path day entry: %w", err)
	}
	return e, nil
}

const StudyLogCategory = "Study log"

func (r *Repo) UpsertPathDayEntry(ctx context.Context, userID, pathID, pathTitle, date string, title *string, content string) (Entry, error) {
	existing, err := r.FindPathDayEntry(ctx, userID, pathID, date)
	if err == nil {
		return r.UpdateEntry(ctx, userID, existing.ID, UpdateEntryRequest{Content: &content, Title: title})
	}
	if !errors.Is(err, ErrNotFound) {
		return Entry{}, err
	}
	if title == nil {
		title = &pathTitle
	}
	return r.CreateEntry(ctx, userID, CreateEntryRequest{
		EntryDate: &date, Category: StudyLogCategory, Subcategory: pathTitle, Title: *title, Content: content, PathID: &pathID,
	})
}

func (r *Repo) UpdateEntry(ctx context.Context, userID, id string, req UpdateEntryRequest) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE concept_sections s
		 SET entry_date  = n.entry_date,
		     subject     = n.subject,
		     concept_key = n.concept_key,
		     title       = n.title,
		     body        = n.body,
		     fingerprint = 'j:' || n.entry_date::text || ':' || n.subject || ':' || content_fingerprint(n.title || E'\n' || n.body),
		     updated_at  = now()
		 FROM (SELECT COALESCE($3::date, entry_date) AS entry_date, COALESCE($4, subject) AS subject,
		              COALESCE($5, concept_key) AS concept_key, COALESCE($6, title) AS title, COALESCE($7, body) AS body
		         FROM concept_sections WHERE id = $1 AND user_id = $2 AND `+journalWhere+`) n
		 WHERE s.id = $1 AND s.user_id = $2 AND s.`+journalWhere+`
		 RETURNING `+qualified(entryColumns),
		id, userID, req.EntryDate, req.Category, req.Subcategory, req.Title, req.Content,
	)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		if db.IsUniqueViolation(err) {
			return Entry{}, ErrDuplicate
		}
		return Entry{}, fmt.Errorf("entries: update entry: %w", err)
	}
	return e, nil
}

func (r *Repo) MergeEntries(ctx context.Context, userID, keepID, otherID string) (kept Entry, removed Entry, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Entry{}, Entry{}, fmt.Errorf("entries: begin merge tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	keepRow := tx.QueryRow(ctx, `SELECT `+entryColumns+` FROM concept_sections WHERE id = $1 AND user_id = $2 AND `+journalWhere+` FOR UPDATE`, keepID, userID)
	keepBefore, err := scanEntry(keepRow)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, Entry{}, ErrNotFound
		}
		return Entry{}, Entry{}, fmt.Errorf("entries: lock kept entry: %w", err)
	}

	otherRow := tx.QueryRow(ctx, `SELECT `+entryColumns+` FROM concept_sections WHERE id = $1 AND user_id = $2 AND `+journalWhere+` FOR UPDATE`, otherID, userID)
	removed, err = scanEntry(otherRow)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, Entry{}, ErrNotFound
		}
		return Entry{}, Entry{}, fmt.Errorf("entries: lock merged-away entry: %w", err)
	}

	mergedContent := keepBefore.Content + "\n\n---\n\n" + removed.Content
	updatedRow := tx.QueryRow(ctx,
		`UPDATE concept_sections
		 SET body = $3, updated_at = now(),
		     fingerprint = 'j:' || entry_date::text || ':' || subject || ':' || content_fingerprint(title || E'\n' || $3)
		 WHERE id = $1 AND user_id = $2 AND `+journalWhere+` RETURNING `+entryColumns,
		keepID, userID, mergedContent)
	kept, err = scanEntry(updatedRow)
	if err != nil {
		return Entry{}, Entry{}, fmt.Errorf("entries: update kept entry: %w", err)
	}

	tag, err := tx.Exec(ctx, `DELETE FROM concept_sections WHERE id = $1 AND user_id = $2 AND `+journalWhere, otherID, userID)
	if err != nil {
		return Entry{}, Entry{}, fmt.Errorf("entries: delete merged-away entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return Entry{}, Entry{}, ErrNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return Entry{}, Entry{}, fmt.Errorf("entries: commit merge: %w", err)
	}
	return kept, removed, nil
}

func (r *Repo) DeleteEntry(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM concept_sections WHERE id = $1 AND user_id = $2 AND `+journalWhere, id, userID)
	if err != nil {
		return fmt.Errorf("entries: delete entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
