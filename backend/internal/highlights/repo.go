package highlights

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/srs"
)

const (
	// cardSourceType is the srs_items.source_type of a highlight's revision card.
	cardSourceType = "highlight"
	// cardFrontPassageRunes caps how much of the passage the templated card
	// front quotes.
	cardFrontPassageRunes = 200
)

// highlightCardFront is the templated front of a highlight's card, shown until
// the annotation_card_generate job replaces it with an AI-written question.
func highlightCardFront(passage string) string {
	p := strings.TrimSpace(passage)
	if r := []rune(p); len(r) > cardFrontPassageRunes {
		p = string(r[:cardFrontPassageRunes]) + "…"
	}
	return `Explain in your own words: "` + p + `"`
}

// ensureCardTx creates the highlight's revision card unless one already exists.
// It reports whether a card was created.
func ensureCardTx(ctx context.Context, tx pgx.Tx, userID, annotationID, passage string) (bool, error) {
	var exists bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM srs_items WHERE annotation_id = $1)`, annotationID,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("highlights: check card: %w", err)
	}
	if exists {
		return false, nil
	}
	if _, err := srs.CreateCardTx(ctx, tx, userID, srs.CreateCardRequest{
		AnnotationID: &annotationID,
		Front:        highlightCardFront(passage),
		Back:         passage,
		SourceType:   cardSourceType,
	}); err != nil {
		return false, fmt.Errorf("highlights: create card: %w", err)
	}
	return true, nil
}

var (
	ErrNotFound = errors.New("highlights: not found")
	ErrNotOwner = errors.New("highlights: not owner")
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// Create inserts the highlight; when it is saved for revision, its card is
// created in the same transaction.
func (r *Repo) Create(ctx context.Context, userID, textHash string, req CreateRequest) (Highlight, error) {
	var h Highlight
	var metaRaw []byte
	meta := map[string]interface{}{}
	if req.Note != nil {
		meta["note"] = *req.Note
	}
	metaBytes, _ := json.Marshal(meta)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Highlight{}, fmt.Errorf("highlights: create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	// The unique index (idx_learning_annotations_highlight_unique) makes the same
	// passage in the same source one highlight; a repeat returns the existing row.
	err = tx.QueryRow(ctx,
		`WITH ins AS (
		   INSERT INTO learning_annotations
		     (user_id, source_type, source_id, annotation_type, text, meta, saved_for_revision)
		   VALUES ($1, $2, $3, 'highlight', $4, $5::jsonb, $6)
		   ON CONFLICT DO NOTHING
		   RETURNING id, user_id, source_type, source_id, text, saved_for_revision, meta, created_at, updated_at
		 )
		 SELECT * FROM ins
		 UNION ALL
		 SELECT id, user_id, source_type, source_id, text, saved_for_revision, meta, created_at, updated_at
		   FROM learning_annotations
		  WHERE annotation_type = 'highlight' AND user_id = $1 AND source_type = $2
		    AND source_id IS NOT DISTINCT FROM $3::uuid AND text_fp = content_fingerprint($4)
		    AND NOT EXISTS (SELECT 1 FROM ins)
		 LIMIT 1`,
		userID, req.SourceType, req.SourceID, req.SelectedText, metaBytes, req.SaveForRevision,
	).Scan(
		&h.ID, &h.UserID, &h.SourceType, &h.SourceID, &h.SelectedText, &h.SavedForRevision, &metaRaw, &h.CreatedAt, &h.UpdatedAt,
	)
	if err != nil {
		return Highlight{}, fmt.Errorf("highlights: create: %w", err)
	}
	if req.SaveForRevision {
		if !h.SavedForRevision {
			if _, err := tx.Exec(ctx, `UPDATE learning_annotations SET saved_for_revision = true, updated_at = now() WHERE id = $1`, h.ID); err != nil {
				return Highlight{}, fmt.Errorf("highlights: create: save for revision: %w", err)
			}
			h.SavedForRevision = true
		}
		if _, err := ensureCardTx(ctx, tx, userID, h.ID, h.SelectedText); err != nil {
			return Highlight{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Highlight{}, fmt.Errorf("highlights: create: commit: %w", err)
	}
	h.TextHash = textHash
	if len(metaRaw) > 0 {
		var metaObj map[string]interface{}
		if err := json.Unmarshal(metaRaw, &metaObj); err == nil {
			if note, ok := metaObj["note"]; ok {
				if noteStr, ok := note.(string); ok {
					h.Note = &noteStr
				}
			}
		}
	}
	return h, nil
}

// GetExplanationByHash looks up the shared explanation cache for the given hash.
// Returns (explanation, true, nil) on hit, (zero, false, nil) on miss.
func (r *Repo) GetExplanationByHash(ctx context.Context, textHash string) (Explanation, bool, error) {
	var e Explanation
	err := r.pool.QueryRow(ctx,
		`SELECT id, text_hash, selected_text, source_type, explanation, diagram, model_used, serve_count, created_at, updated_at
		 FROM highlight_explanations WHERE text_hash = $1`, textHash,
	).Scan(
		&e.ID, &e.TextHash, &e.SelectedText, &e.SourceType, &e.Explanation, &e.Diagram,
		&e.ModelUsed, &e.ServeCount, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Explanation{}, false, nil
		}
		return Explanation{}, false, fmt.Errorf("highlights: get explanation by hash: %w", err)
	}
	return e, true, nil
}

// IncrementServeCount bumps the serve_count for a cache hit — this is the
// token-savings counter used by the analytics endpoint.
func (r *Repo) IncrementServeCount(ctx context.Context, textHash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE highlight_explanations
		 SET serve_count = serve_count + 1, updated_at = now()
		 WHERE text_hash = $1`, textHash)
	if err != nil {
		return fmt.Errorf("highlights: increment serve count: %w", err)
	}
	return nil
}

// InsertExplanation stores a freshly generated explanation. diagram is nil when
// the AI decided a flowchart wouldn't add anything for this particular text.
// ON CONFLICT handles the race where two simultaneous cache misses both call the LLM;
// the loser's INSERT updates serve_count instead of creating a duplicate row.
func (r *Repo) InsertExplanation(ctx context.Context, textHash, selectedText, sourceType, explanation, modelUsed string, diagram *string) (Explanation, error) {
	var e Explanation
	err := r.pool.QueryRow(ctx,
		`INSERT INTO highlight_explanations
		   (text_hash, selected_text, source_type, explanation, diagram, model_used, serve_count)
		 VALUES ($1, $2, $3, $4, $5, $6, 1)
		 ON CONFLICT (text_hash) DO UPDATE
		   SET serve_count = highlight_explanations.serve_count + 1,
		       updated_at  = now()
		 RETURNING id, text_hash, selected_text, source_type, explanation, diagram, model_used, serve_count, created_at, updated_at`,
		textHash, selectedText, sourceType, explanation, diagram, modelUsed,
	).Scan(
		&e.ID, &e.TextHash, &e.SelectedText, &e.SourceType, &e.Explanation, &e.Diagram,
		&e.ModelUsed, &e.ServeCount, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return Explanation{}, fmt.Errorf("highlights: insert explanation: %w", err)
	}
	return e, nil
}

// ToggleRevision updates the saved_for_revision flag on a user-owned highlight
// and, in the same transaction, creates its revision card when turned on or
// deletes the card (if never reviewed) when turned off. When note is non-nil it
// replaces the note in the meta jsonb (nil leaves the note unchanged; a pointer
// to an empty string clears it). Reports whether a card was newly created.
// Returns ErrNotFound when the highlight does not exist or belongs to another user.
func (r *Repo) ToggleRevision(ctx context.Context, highlightID, userID string, save bool, note *string) (Highlight, bool, error) {
	var h Highlight
	var metaRaw []byte
	var textHash string

	var metaJSON []byte
	if note != nil {
		metaJSON, _ = json.Marshal(map[string]interface{}{"note": *note})
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Highlight{}, false, fmt.Errorf("highlights: toggle revision: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	err = tx.QueryRow(ctx,
		`UPDATE learning_annotations
		 SET saved_for_revision = $1, meta = COALESCE($4::jsonb, meta), updated_at = now()
		 WHERE id = $2 AND user_id = $3 AND annotation_type = 'highlight'
		 RETURNING id, user_id, source_type, source_id, text, saved_for_revision, meta, created_at, updated_at`,
		save, highlightID, userID, metaJSON,
	).Scan(
		&h.ID, &h.UserID, &h.SourceType, &h.SourceID, &h.SelectedText, &h.SavedForRevision, &metaRaw, &h.CreatedAt, &h.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Highlight{}, false, ErrNotFound
		}
		return Highlight{}, false, fmt.Errorf("highlights: toggle revision: %w", err)
	}

	created := false
	if save {
		created, err = ensureCardTx(ctx, tx, userID, h.ID, h.SelectedText)
	} else {
		err = srs.DeleteUnreviewedByAnnotationTx(ctx, tx, h.ID)
	}
	if err != nil {
		return Highlight{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Highlight{}, false, fmt.Errorf("highlights: toggle revision: commit: %w", err)
	}

	// Extract note from meta
	if len(metaRaw) > 0 {
		var metaObj map[string]interface{}
		if err := json.Unmarshal(metaRaw, &metaObj); err == nil {
			if noteVal, ok := metaObj["note"]; ok {
				if noteStr, ok := noteVal.(string); ok {
					h.Note = &noteStr
				}
			}
		}
	}

	// Note: text_hash is computed from selected_text, not stored in learning_annotations
	h.TextHash = textHash
	return h, created, nil
}

// List returns the caller's highlights, newest first, filtered by f, with the
// cached explanation LEFT JOINed in where available. The join key mirrors
// computeHash in service.go (lowercased trimmed text | source type | source id).
func (r *Repo) List(ctx context.Context, userID string, f ListFilter, p pagination.Params) (pagination.Page[Highlight], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[Highlight]{
		Select: `SELECT la.id, la.user_id, la.source_type, la.source_id, la.text, la.saved_for_revision, la.meta,
		        la.created_at, la.updated_at,
		        he.id, he.text_hash, he.selected_text, he.source_type, he.explanation, he.diagram,
		        he.model_used, he.serve_count, he.created_at, he.updated_at
		 FROM learning_annotations la
		 LEFT JOIN highlight_explanations he
		        ON he.text_hash = encode(sha256(convert_to(lower(btrim(la.text)) || '|' || la.source_type || '|' || coalesce(la.source_id::text, ''), 'UTF8')), 'hex')
		 WHERE la.user_id = $1 AND la.annotation_type = 'highlight'
		   AND ($2::text IS NULL OR la.source_type = $2)
		   AND ($3::uuid IS NULL OR la.source_id = $3::uuid)
		   AND (NOT $4 OR la.saved_for_revision)`,
		Args:    []any{userID, f.SourceType, f.SourceID, f.SavedOnly},
		TimeCol: "la.created_at",
		IDCol:   "la.id",
		Scan:    scanHighlightRow,
		Key:     func(h Highlight) (time.Time, string) { return h.CreatedAt, h.ID },
	})
	if err != nil {
		return pagination.Page[Highlight]{}, fmt.Errorf("highlights: list: %w", err)
	}
	return page, nil
}

// scanHighlightRow scans one List row: the annotation plus its optional cached explanation.
func scanHighlightRow(rows pgx.Rows) (Highlight, error) {
	var h Highlight
	var e Explanation
	var metaRaw []byte
	var (
		eID, eHash, eText, eSrcType, eExpl, eDiagram, eModel *string
		eServe                                               *int
		eCreatedAt, eUpdatedAt                               *time.Time
	)
	if err := rows.Scan(
		&h.ID, &h.UserID, &h.SourceType, &h.SourceID, &h.SelectedText, &h.SavedForRevision, &metaRaw,
		&h.CreatedAt, &h.UpdatedAt,
		&eID, &eHash, &eText, &eSrcType, &eExpl, &eDiagram, &eModel, &eServe, &eCreatedAt, &eUpdatedAt,
	); err != nil {
		return h, fmt.Errorf("highlights: scan list: %w", err)
	}
	if len(metaRaw) > 0 {
		var metaObj map[string]interface{}
		if err := json.Unmarshal(metaRaw, &metaObj); err == nil {
			if noteVal, ok := metaObj["note"]; ok {
				if noteStr, ok := noteVal.(string); ok {
					h.Note = &noteStr
				}
			}
		}
	}
	if eID != nil {
		e.ID = *eID
		e.TextHash = *eHash
		e.SelectedText = *eText
		e.SourceType = *eSrcType
		e.Explanation = *eExpl
		e.Diagram = eDiagram
		e.ModelUsed = *eModel
		e.ServeCount = *eServe
		e.CreatedAt = *eCreatedAt
		e.UpdatedAt = *eUpdatedAt
		h.Explanation = &e
	}
	return h, nil
}

// TopExplanations returns the most-served cached explanations for the analytics dashboard.
func (r *Repo) TopExplanations(ctx context.Context, limit int) ([]AnalyticsEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT text_hash, selected_text, source_type, serve_count, model_used, created_at
		 FROM highlight_explanations
		 ORDER BY serve_count DESC
		 LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("highlights: top explanations: %w", err)
	}
	defer rows.Close()

	out := []AnalyticsEntry{}
	for rows.Next() {
		var e AnalyticsEntry
		if err := rows.Scan(&e.TextHash, &e.SelectedText, &e.SourceType, &e.ServeCount, &e.ModelUsed, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("highlights: scan analytics entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
