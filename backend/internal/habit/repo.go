package habit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("habit: not found")

type Repo struct {
	pool *pgxpool.Pool
}

// DBTX is the query surface shared by the pool and an in-flight transaction,
// so the *Tx repo variants run the same SQL inside a caller's transaction.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// Create inserts a habit, appending it after the user's existing habits and
// assigning it the next slot in the fixed color palette (rotating by how
// many habits the user already has) so a freshly added habit never lands on
// the same color as the one before it.
func (r *Repo) Create(ctx context.Context, userID string, req CreateRequest) (Habit, error) {
	return r.CreateTx(ctx, r.pool, userID, req)
}

// CreateTx is Create inside the caller's transaction.
func (r *Repo) CreateTx(ctx context.Context, db DBTX, userID string, req CreateRequest) (Habit, error) {
	// Weekdays defaults to a non-nil empty slice so pgx encodes it as '{}'
	// rather than NULL against the NOT NULL column.
	weekdays := req.Weekdays
	if weekdays == nil {
		weekdays = []int32{}
	}
	customFields := req.CustomFields
	if customFields == nil {
		customFields = []CustomField{}
	}
	customFieldsJSON, err := json.Marshal(customFields)
	if err != nil {
		return Habit{}, fmt.Errorf("habit: encode custom fields: %w", err)
	}
	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}

	var h Habit
	var customFieldsRaw []byte
	err = db.QueryRow(ctx,
		`WITH existing AS (
		     SELECT COUNT(*) AS n, COALESCE(MAX(sort_order) + 1, 0) AS next_order
		     FROM habits WHERE user_id = $1
		 )
		 INSERT INTO habits (user_id, name, cadence, sort_order, color, target_count, weekdays, type, custom_fields, icon, tags)
		 SELECT $1, $2, $3, next_order,
		        (ARRAY['blue','orange','aqua','yellow','magenta','green','violet','red'])[(n % 8) + 1],
		        $4, $5, $6, $7::jsonb, $8, $9
		 FROM existing
		 RETURNING id, user_id, name, cadence, sort_order, color, target_count, weekdays, type, custom_fields, icon, tags, created_at`,
		userID, req.Name, req.Cadence, req.TargetCount, weekdays, req.Type, customFieldsJSON, req.Icon, tags,
	).Scan(&h.ID, &h.UserID, &h.Name, &h.Cadence, &h.SortOrder, &h.Color, &h.TargetCount, &h.Weekdays, &h.Type, &customFieldsRaw, &h.Icon, &h.Tags, &h.CreatedAt)
	if err != nil {
		return Habit{}, fmt.Errorf("habit: create: %w", err)
	}
	if err := json.Unmarshal(customFieldsRaw, &h.CustomFields); err != nil {
		return Habit{}, fmt.Errorf("habit: decode custom fields: %w", err)
	}
	return h, nil
}

// Get returns a user-owned habit. Returns ErrNotFound if it doesn't exist or
// belongs to another user.
func (r *Repo) Get(ctx context.Context, habitID, userID string) (Habit, error) {
	return r.GetTx(ctx, r.pool, habitID, userID)
}

// GetTx is Get inside the caller's transaction.
func (r *Repo) GetTx(ctx context.Context, db DBTX, habitID, userID string) (Habit, error) {
	var h Habit
	var customFieldsRaw []byte
	err := db.QueryRow(ctx,
		`SELECT id, user_id, name, cadence, sort_order, color, target_count, weekdays, type, custom_fields, icon, tags, created_at
		 FROM habits WHERE id = $1 AND user_id = $2`, habitID, userID,
	).Scan(&h.ID, &h.UserID, &h.Name, &h.Cadence, &h.SortOrder, &h.Color, &h.TargetCount, &h.Weekdays, &h.Type, &customFieldsRaw, &h.Icon, &h.Tags, &h.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Habit{}, ErrNotFound
	}
	if err != nil {
		return Habit{}, fmt.Errorf("habit: get: %w", err)
	}
	if err := json.Unmarshal(customFieldsRaw, &h.CustomFields); err != nil {
		return Habit{}, fmt.Errorf("habit: decode custom fields: %w", err)
	}
	return h, nil
}

// Update applies whichever fields of req are non-nil to a user-owned habit —
// each field its own single-column UPDATE, scoped to this one row, so
// changing a habit's color/icon/tags today never touches any other habit's
// row or any completions row (past months stay exactly as they were).
// Returns ErrNotFound if the habit doesn't exist or belongs to another user.
func (r *Repo) Update(ctx context.Context, habitID, userID string, req UpdateRequest) error {
	ok, err := r.owned(ctx, habitID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if req.Color != nil {
		if _, err := r.pool.Exec(ctx, `UPDATE habits SET color = $1 WHERE id = $2`, *req.Color, habitID); err != nil {
			return fmt.Errorf("habit: update color: %w", err)
		}
	}
	if req.Icon != nil {
		if _, err := r.pool.Exec(ctx, `UPDATE habits SET icon = $1 WHERE id = $2`, *req.Icon, habitID); err != nil {
			return fmt.Errorf("habit: update icon: %w", err)
		}
	}
	if req.Tags != nil {
		tags := *req.Tags
		if tags == nil {
			tags = []string{}
		}
		if _, err := r.pool.Exec(ctx, `UPDATE habits SET tags = $1 WHERE id = $2`, tags, habitID); err != nil {
			return fmt.Errorf("habit: update tags: %w", err)
		}
	}
	return nil
}

// Delete removes a user-owned habit and its completions in one transaction.
// Returns ErrNotFound when the habit does not exist or belongs to another user.
func (r *Repo) Delete(ctx context.Context, habitID, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("habit: delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	tag, err := tx.Exec(ctx,
		`DELETE FROM habits WHERE id = $1 AND user_id = $2`, habitID, userID)
	if err != nil {
		return fmt.Errorf("habit: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM completions WHERE user_id = $1 AND subject_type = 'habit' AND subject_id = $2`,
		userID, habitID); err != nil {
		return fmt.Errorf("habit: delete completions: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("habit: delete: commit: %w", err)
	}
	return nil
}

// ListForRange returns userID's habits, ordered for display, and every
// completion of theirs whose occurred_on falls within [rangeStart, rangeEnd].
func (r *Repo) ListForRange(ctx context.Context, userID string, rangeStart, rangeEnd time.Time) ([]Habit, []Completion, error) {
	hrows, err := r.pool.Query(ctx,
		`SELECT id, user_id, name, cadence, sort_order, color, target_count, weekdays, type, custom_fields, icon, tags, created_at
		 FROM habits WHERE user_id = $1 ORDER BY sort_order, created_at`, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("habit: list habits: %w", err)
	}
	habits := []Habit{}
	for hrows.Next() {
		var h Habit
		var customFieldsRaw []byte
		if err := hrows.Scan(&h.ID, &h.UserID, &h.Name, &h.Cadence, &h.SortOrder, &h.Color, &h.TargetCount, &h.Weekdays, &h.Type, &customFieldsRaw, &h.Icon, &h.Tags, &h.CreatedAt); err != nil {
			hrows.Close()
			return nil, nil, fmt.Errorf("habit: scan habit: %w", err)
		}
		if err := json.Unmarshal(customFieldsRaw, &h.CustomFields); err != nil {
			hrows.Close()
			return nil, nil, fmt.Errorf("habit: decode custom fields: %w", err)
		}
		habits = append(habits, h)
	}
	hrows.Close()
	if err := hrows.Err(); err != nil {
		return nil, nil, fmt.Errorf("habit: list habits: %w", err)
	}

	crows, err := r.pool.Query(ctx,
		`SELECT subject_id, occurred_on, count, metadata
		 FROM completions
		 WHERE user_id = $1 AND subject_type = 'habit' AND occurred_on BETWEEN $2 AND $3
		 ORDER BY occurred_on`,
		userID, rangeStart, rangeEnd)
	if err != nil {
		return nil, nil, fmt.Errorf("habit: list completions: %w", err)
	}
	defer crows.Close()

	completions := []Completion{}
	for crows.Next() {
		var c Completion
		var periodStart time.Time
		var metadataRaw []byte
		if err := crows.Scan(&c.HabitID, &periodStart, &c.Count, &metadataRaw); err != nil {
			return nil, nil, fmt.Errorf("habit: scan completion: %w", err)
		}
		c.PeriodStart = periodStart.Format("2006-01-02")
		if err := json.Unmarshal(metadataRaw, &c.Metadata); err != nil {
			return nil, nil, fmt.Errorf("habit: decode completion metadata: %w", err)
		}
		completions = append(completions, c)
	}
	return habits, completions, crows.Err()
}

// owned reports whether habitID exists and belongs to userID.
func (r *Repo) owned(ctx context.Context, habitID, userID string) (bool, error) {
	return r.ownedTx(ctx, r.pool, habitID, userID)
}

func (r *Repo) ownedTx(ctx context.Context, db DBTX, habitID, userID string) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM habits WHERE id = $1 AND user_id = $2)`,
		habitID, userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("habit: check ownership: %w", err)
	}
	return exists, nil
}

// SetCompletion adds one check-in to periodStart for a user-owned habit.
// Idempotent past the habit's target_count — an "any N times a week" habit
// caps its count there instead of growing unbounded, and a target_count-1
// habit (daily/monthly/specific-weekday weekly) behaves exactly as a plain
// presence check always did. Returns ErrNotFound if the habit doesn't exist
// or belongs to another user.
func (r *Repo) SetCompletion(ctx context.Context, habitID, userID string, periodStart time.Time) error {
	return r.SetCompletionTx(ctx, r.pool, habitID, userID, periodStart)
}

// SetCompletionTx is SetCompletion inside the caller's transaction.
func (r *Repo) SetCompletionTx(ctx context.Context, db DBTX, habitID, userID string, periodStart time.Time) error {
	ok, err := r.ownedTx(ctx, db, habitID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, count)
		 VALUES ($1, 'habit', $2, $3, 1)
		 ON CONFLICT (user_id, subject_id, occurred_on) WHERE subject_type = 'habit' DO UPDATE
		 SET count = LEAST(completions.count + 1,
		     (SELECT target_count FROM habits WHERE id = $4))`,
		userID, habitID, periodStart, habitID,
	); err != nil {
		return fmt.Errorf("habit: set completion: %w", err)
	}
	return nil
}

// GetCompletion returns periodStart's completion of a user-owned habit; ErrNotFound when the
// period is unmarked or the habit isn't userID's.
func (r *Repo) GetCompletion(ctx context.Context, habitID, userID string, periodStart time.Time) (Completion, error) {
	c := Completion{HabitID: habitID, PeriodStart: periodStart.Format("2006-01-02")}
	var metadataRaw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT count, metadata FROM completions
		 WHERE user_id = $1 AND subject_type = 'habit' AND subject_id = $2 AND occurred_on = $3`,
		userID, habitID, periodStart,
	).Scan(&c.Count, &metadataRaw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Completion{}, ErrNotFound
		}
		return Completion{}, fmt.Errorf("habit: get completion: %w", err)
	}
	if err := json.Unmarshal(metadataRaw, &c.Metadata); err != nil {
		return Completion{}, fmt.Errorf("habit: decode completion metadata: %w", err)
	}
	return c, nil
}

// RestoreCompletion puts periodStart back to a GetCompletion snapshot: before nil deletes the
// row, otherwise its count and metadata are written back. ErrNotFound if the habit isn't userID's.
func (r *Repo) RestoreCompletion(ctx context.Context, habitID, userID string, periodStart time.Time, before *Completion) error {
	if before == nil {
		return r.ClearCompletion(ctx, habitID, userID, periodStart)
	}
	ok, err := r.owned(ctx, habitID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	metadata := before.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("habit: encode completion metadata: %w", err)
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, count, metadata)
		 VALUES ($1, 'habit', $2, $3, $4, $5::jsonb)
		 ON CONFLICT (user_id, subject_id, occurred_on) WHERE subject_type = 'habit'
		 DO UPDATE SET count = EXCLUDED.count, metadata = EXCLUDED.metadata`,
		userID, habitID, periodStart, before.Count, metadataJSON,
	); err != nil {
		return fmt.Errorf("habit: restore completion: %w", err)
	}
	return nil
}

// ClearCompletion unmarks periodStart for a user-owned habit. Idempotent —
// clearing an already-unmarked period is a no-op. Returns ErrNotFound if the
// habit doesn't exist or belongs to another user.
func (r *Repo) ClearCompletion(ctx context.Context, habitID, userID string, periodStart time.Time) error {
	ok, err := r.owned(ctx, habitID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if _, err := r.pool.Exec(ctx,
		`DELETE FROM completions
		 WHERE user_id = $1 AND subject_type = 'habit' AND subject_id = $2 AND occurred_on = $3`,
		userID, habitID, periodStart,
	); err != nil {
		return fmt.Errorf("habit: clear completion: %w", err)
	}
	return nil
}

// UpsertCompletionMetadata saves periodStart's structured entry for a
// user-owned habit. If the period has no completion row yet, one is created
// with count=1 — saving an entry (e.g. today's workout) also checks the
// habit off for that day, same as clicking its grid cell would. Returns
// ErrNotFound if the habit doesn't exist or belongs to another user.
func (r *Repo) UpsertCompletionMetadata(ctx context.Context, habitID, userID string, periodStart time.Time, metadata map[string]any) error {
	return r.UpsertCompletionMetadataTx(ctx, r.pool, habitID, userID, periodStart, metadata)
}

// UpsertCompletionMetadataTx is UpsertCompletionMetadata inside the caller's
// transaction.
func (r *Repo) UpsertCompletionMetadataTx(ctx context.Context, db DBTX, habitID, userID string, periodStart time.Time, metadata map[string]any) error {
	ok, err := r.ownedTx(ctx, db, habitID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("habit: encode completion metadata: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, count, metadata)
		 VALUES ($1, 'habit', $2, $3, 1, $4::jsonb)
		 ON CONFLICT (user_id, subject_id, occurred_on) WHERE subject_type = 'habit'
		 DO UPDATE SET metadata = EXCLUDED.metadata`,
		userID, habitID, periodStart, metadataJSON,
	); err != nil {
		return fmt.Errorf("habit: set completion metadata: %w", err)
	}
	return nil
}
