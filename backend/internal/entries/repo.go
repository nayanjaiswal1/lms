package entries

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/usertz"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/db"
)

type Repo struct {
	pool *pgxpool.Pool
}

// NewRepo constructs a Repo over the shared connection pool.
func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// ErrNotFound is returned when an entry does not exist, or belongs to a
// different user than the one asking.
var ErrNotFound = errors.New("entries: not found")

// ErrDuplicate means an edit would make the entry identical (same day, category, title and text) to another one.
var ErrDuplicate = errors.New("entries: duplicate entry")

// journalMatchThreshold — the minimum pg_trgm similarity score trusted
// before surfacing two entry titles as "about the same thing," mirroring
// courses.selfContentMatchThreshold (internal/courses/repo.go).
const journalMatchThreshold = 0.3

const similarEntriesLimit = 5

const entryColumns = `id, user_id, entry_type, entry_date, category, subcategory, title, content, path_id::text, ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at`

// dbtx is the query surface shared by the pool and an in-flight transaction.
type dbtx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// scanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query), so
// scanEntry works for either without duplicating the Scan call shape.
type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(row scanner) (Entry, error) {
	var e Entry
	var entryDate time.Time
	var aiRaw []byte
	var analyzedHash *string
	err := row.Scan(&e.ID, &e.UserID, &e.EntryType, &entryDate, &e.Category, &e.Subcategory, &e.Title, &e.Content, &e.PathID,
		&aiRaw, &analyzedHash, &e.AnalyzedAt, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return Entry{}, fmt.Errorf("entries.scanEntry: %w", err)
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

// ListEntries returns userID's entries, newest day first, optionally
// narrowed by exact category match and/or a title/content substring search.
func (r *Repo) ListEntries(ctx context.Context, userID string, filter ListEntriesFilter) ([]Entry, error) {
	query := `SELECT ` + entryColumns + ` FROM entries WHERE entry_type = 'journal' AND user_id = $1`
	args := []any{userID}
	if filter.Category != "" {
		args = append(args, filter.Category)
		query += fmt.Sprintf(" AND category = $%d", len(args))
	}
	if filter.Subcategory != "" {
		args = append(args, filter.Subcategory)
		query += fmt.Sprintf(" AND subcategory = $%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		query += fmt.Sprintf(" AND (title ILIKE $%d OR content ILIKE $%d)", len(args), len(args))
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

// ListCategories returns the distinct category -> subcategories tree userID
// has used, backing the frontend's nested filter chips. Rows come back
// ordered by category then subcategory, so a single pass groups them without
// a second query.
func (r *Repo) ListCategories(ctx context.Context, userID string) ([]CategoryNode, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT category, subcategory FROM entries
		 WHERE entry_type = 'journal' AND user_id = $1 ORDER BY category, subcategory`, userID)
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

// GetEntry returns one entry — ownership is baked into the WHERE clause
// itself, since every row has exactly one owner via its own user_id column
// (unlike paths, which needs a separate join-table ownership check).
func (r *Repo) GetEntry(ctx context.Context, userID, id string) (Entry, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+entryColumns+` FROM entries WHERE id = $1 AND user_id = $2 AND entry_type = 'journal'`, id, userID)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: get entry: %w", err)
	}
	return e, nil
}

// FindSimilarEntries returns userID's own entries whose title clears
// journalMatchThreshold against title, closest match first — cross-category
// on purpose, since the same topic can resurface under a differently-typed
// tag. excludeID, if non-empty, omits that entry (its own row, right after
// creating it). Purely informational: never merges or blocks a create,
// since journal entries are dated log rows, not course content to fold
// together.
//
// ponytail: title-only trigram match, the same mechanism courses already
// trusts for this; upgrade to pgvector/embedding similarity over content
// only if trigram misses too many semantically-similar-but-differently-
// worded entries in practice. The AI connector already does that on top of this
// query for its own writes (mcpconnect/related.go, content_embeddings).
func (r *Repo) FindSimilarEntries(ctx context.Context, userID, title, excludeID string) ([]Entry, error) {
	query := `SELECT ` + entryColumns + ` FROM entries
		WHERE entry_type = 'journal' AND user_id = $1 AND similarity(title, $2) > $3`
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

// similarPairsLimit bounds the self-join below — personal-journal scale
// doesn't need real pagination, but an unbounded self-join deserves a floor.
const similarPairsLimit = 500

// CreateEntry inserts a new entry. req.EntryDate nil defaults to today via
// the SQL COALESCE — the handler is responsible for turning an empty string
// into nil before this is called.
func (r *Repo) CreateEntry(ctx context.Context, userID string, req CreateEntryRequest) (Entry, error) {
	return createEntry(ctx, r.pool, userID, req)
}

// CreateEntryTx is CreateEntry inside a caller-owned transaction — the
// diary review files "learned" spans as journal entries in the same
// transaction as its habit/task writes.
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
		`INSERT INTO entries (user_id, entry_type, entry_date, category, subcategory, title, content, path_id)
		 SELECT $1, 'journal', $2::date, $3, $4, $5, $6, $7::uuid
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
	// No row: either the path is not the caller's (ErrNotFound) or the unique
	// index swallowed a repeat (return the entry already stored).
	existing, err := scanEntry(db.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM entries
		  WHERE entry_type = 'journal' AND user_id = $1 AND entry_date = $2::date
		    AND category = $3 AND body_fp = content_fingerprint($4 || E'\n' || $5)`,
		userID, req.EntryDate, req.Category, req.Title, req.Content))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: find existing entry: %w", err)
	}
	return existing, nil
}

// FindPathDayEntry returns the caller's study-log entry for a path on a date (the newest if several), or
// ErrNotFound.
func (r *Repo) FindPathDayEntry(ctx context.Context, userID, pathID, date string) (Entry, error) {
	e, err := scanEntry(r.pool.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM entries
		  WHERE entry_type = 'journal' AND user_id = $1 AND path_id = $2::uuid AND entry_date = $3::date
		  ORDER BY created_at DESC LIMIT 1`, userID, pathID, date))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("entries: find path day entry: %w", err)
	}
	return e, nil
}

// StudyLogCategory is the journal category of path-linked study logs; the path title is the subcategory.
const StudyLogCategory = "Study log"

// UpsertPathDayEntry writes the caller's study log for a path on a date: replaces the content (and title, when
// given) of the day's entry, or creates it. One log per path per day. pathTitle must come from a path the
// caller tracks.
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

// UpdateEntry applies a partial update. Nil fields are left unchanged.
func (r *Repo) UpdateEntry(ctx context.Context, userID, id string, req UpdateEntryRequest) (Entry, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE entries
		 SET entry_date  = COALESCE($3::date, entry_date),
		     category    = COALESCE($4, category),
		     subcategory = COALESCE($5, subcategory),
		     title       = COALESCE($6, title),
		     content     = COALESCE($7, content),
		     updated_at  = now()
		 WHERE id = $1 AND user_id = $2 AND entry_type = 'journal'
		 RETURNING `+entryColumns,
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

// MergeEntries combines otherID's content onto keepID and deletes otherID,
// atomically — both rows are locked first so a concurrent edit/delete can't
// interleave. Returns the updated kept entry and the full pre-delete
// snapshot of the removed entry (the caller holds it for a Ctrl+Z undo).
func (r *Repo) MergeEntries(ctx context.Context, userID, keepID, otherID string) (kept Entry, removed Entry, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Entry{}, Entry{}, fmt.Errorf("entries: begin merge tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	keepRow := tx.QueryRow(ctx, `SELECT `+entryColumns+` FROM entries WHERE id = $1 AND user_id = $2 AND entry_type = 'journal' FOR UPDATE`, keepID, userID)
	keepBefore, err := scanEntry(keepRow)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, Entry{}, ErrNotFound
		}
		return Entry{}, Entry{}, fmt.Errorf("entries: lock kept entry: %w", err)
	}

	otherRow := tx.QueryRow(ctx, `SELECT `+entryColumns+` FROM entries WHERE id = $1 AND user_id = $2 AND entry_type = 'journal' FOR UPDATE`, otherID, userID)
	removed, err = scanEntry(otherRow)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, Entry{}, ErrNotFound
		}
		return Entry{}, Entry{}, fmt.Errorf("entries: lock merged-away entry: %w", err)
	}

	mergedContent := keepBefore.Content + "\n\n---\n\n" + removed.Content
	updatedRow := tx.QueryRow(ctx,
		`UPDATE entries SET content = $3, updated_at = now() WHERE id = $1 AND user_id = $2 AND entry_type = 'journal' RETURNING `+entryColumns,
		keepID, userID, mergedContent)
	kept, err = scanEntry(updatedRow)
	if err != nil {
		return Entry{}, Entry{}, fmt.Errorf("entries: update kept entry: %w", err)
	}

	tag, err := tx.Exec(ctx, `DELETE FROM entries WHERE id = $1 AND user_id = $2 AND entry_type = 'journal'`, otherID, userID)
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

// DeleteEntry permanently deletes an entry the caller owns.
func (r *Repo) DeleteEntry(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM entries WHERE id = $1 AND user_id = $2 AND entry_type = 'journal'`, id, userID)
	if err != nil {
		return fmt.Errorf("entries: delete entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
