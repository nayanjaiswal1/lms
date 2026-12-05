package dedupe

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	CandEntry    = "entry"
	CandPathItem = "path_item"
	CandCategory = "category"
)

const (
	ReasonSameTitle      = "same_title"
	ReasonSimilarMeaning = "similar_meaning"
	ReasonSimilarTitle   = "similar_title"
	ReasonSharedTerms    = "shared_terms"
	ReasonSameName       = "same_name"
	ReasonSimilarName    = "similar_name"
)

var ErrCandidateNotFound = errors.New("dedupe: candidate not found")

func Record(ctx context.Context, db DB, userID, kind, a, b string, score float64, reason, detail string) error {
	if a == b || a == "" || b == "" {
		return nil
	}
	if a > b {
		a, b = b, a
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO duplicate_candidates (user_id, kind, a_id, b_id, score, reason, detail)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id, kind, a_id, b_id) DO UPDATE
		   SET score = EXCLUDED.score, reason = EXCLUDED.reason, detail = EXCLUDED.detail
		 WHERE duplicate_candidates.status = 'pending' AND EXCLUDED.score > duplicate_candidates.score`,
		userID, kind, a, b, score, reason, detail); err != nil {
		return fmt.Errorf("dedupe.Record: %w", err)
	}
	return nil
}

const liveSQL = `(dc.kind = 'category'
	OR (dc.kind = 'entry'
	    AND EXISTS (SELECT 1 FROM entries e WHERE e.id = (CASE WHEN dc.kind = 'entry' THEN dc.a_id END)::uuid AND e.user_id = dc.user_id)
	    AND EXISTS (SELECT 1 FROM entries e WHERE e.id = (CASE WHEN dc.kind = 'entry' THEN dc.b_id END)::uuid AND e.user_id = dc.user_id))
	OR (dc.kind = 'path_item' AND EXISTS (
	    SELECT 1 FROM path_items a JOIN path_items b ON b.id = (CASE WHEN dc.kind = 'path_item' THEN dc.b_id END)::uuid
	     WHERE a.id = (CASE WHEN dc.kind = 'path_item' THEN dc.a_id END)::uuid
	       AND NOT (a.topic_tag = b.topic_tag AND a.path_id <> b.path_id))))`

type Side struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Where    string     `json:"where"`
	Link     string     `json:"link"`
	Category string     `json:"category"`
	Date     *string    `json:"date,omitempty"`
	Body     string     `json:"body"`
	Notes    string     `json:"notes,omitempty"`
	Status   string     `json:"status,omitempty"`
	Count    int        `json:"count,omitempty"`
	Updated  *time.Time `json:"updated_at,omitempty"`
}

type Candidate struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Score     float64   `json:"score"`
	Reason    string    `json:"reason"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
	A         Side      `json:"a"`
	B         Side      `json:"b"`
}

const listLimit = 50

func List(ctx context.Context, db DB, userID string, kinds []string, offset int) ([]Candidate, bool, error) {
	rows, err := db.Query(ctx,
		`SELECT dc.id::text, dc.kind, dc.a_id, dc.b_id, dc.score, dc.reason, dc.detail, dc.created_at
		   FROM duplicate_candidates dc
		  WHERE dc.user_id = $1 AND dc.status = 'pending' AND dc.kind = ANY($2) AND `+liveSQL+`
		  ORDER BY dc.score DESC, dc.created_at, dc.id
		  LIMIT $3 OFFSET $4`, userID, kinds, listLimit+1, max(offset, 0))
	if err != nil {
		return nil, false, fmt.Errorf("dedupe.List: %w", err)
	}
	type row struct {
		c    Candidate
		a, b string
	}
	raw, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		err := r.Scan(&x.c.ID, &x.c.Kind, &x.a, &x.b, &x.c.Score, &x.c.Reason, &x.c.Detail, &x.c.CreatedAt)
		return x, err
	})
	if err != nil {
		return nil, false, fmt.Errorf("dedupe.List: %w", err)
	}
	more := len(raw) > listLimit
	raw = raw[:min(len(raw), listLimit)]

	ids := map[string][]string{}
	for _, x := range raw {
		ids[x.c.Kind] = append(ids[x.c.Kind], x.a, x.b)
	}
	sides := map[string]Side{}
	if err := loadEntrySides(ctx, db, userID, ids[CandEntry], sides); err != nil {
		return nil, false, err
	}
	if err := loadItemSides(ctx, db, userID, ids[CandPathItem], sides); err != nil {
		return nil, false, err
	}
	if len(ids[CandCategory]) > 0 {
		cats, err := loadCategories(ctx, db, userID)
		if err != nil {
			return nil, false, err
		}
		for _, c := range cats {
			sides["category:"+c.Name] = Side{ID: c.Name, Title: c.Name, Count: c.Count, Link: "/diary/journal?category=" + url.QueryEscape(c.Name)}
		}
	}

	out := []Candidate{}
	for _, x := range raw {
		key := ""
		if x.c.Kind == CandCategory {
			key = "category:"
		}
		a, okA := sides[key+x.a]
		b, okB := sides[key+x.b]
		if !okA || !okB {
			continue
		}
		x.c.A, x.c.B = a, b
		out = append(out, x.c)
	}
	return out, more, nil
}

func loadEntrySides(ctx context.Context, db DB, userID string, ids []string, into map[string]Side) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := db.Query(ctx,
		`SELECT id::text, title, category || ' / ' || subcategory, category, entry_date::text, left(content, 4000), updated_at
		   FROM entries WHERE user_id = $1 AND entry_type = 'journal' AND id::text = ANY($2)`, userID, ids)
	if err != nil {
		return fmt.Errorf("dedupe: entry sides: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s Side
		var date string
		var updated time.Time
		if err := rows.Scan(&s.ID, &s.Title, &s.Where, &s.Category, &date, &s.Body, &updated); err != nil {
			return fmt.Errorf("dedupe: entry sides: %w", err)
		}
		s.Date, s.Updated, s.Link = &date, &updated, "/journal/"+s.ID+"/edit"
		into[s.ID] = s
	}
	return rows.Err()
}

const notesTextSQL = `left(coalesce((SELECT string_agg(t #>> '{}', ' ') FROM jsonb_path_query(upp.notes, 'strict $.**.text') t), ''), 2000)`

func loadItemSides(ctx context.Context, db DB, userID string, ids []string, into map[string]Side) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := db.Query(ctx,
		`SELECT si.id::text, si.title, p.name, p.slug, coalesce(si.category, ''), left(coalesce(si.description, ''), 4000),
		        `+notesTextSQL+`, coalesce(upp.status, 'todo')
		   FROM path_items si
		   JOIN paths p ON p.id = si.path_id AND p.deleted_at IS NULL
		   JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $1 AND up.role = 'owner'
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $1
		  WHERE si.id::text = ANY($2)`, userID, ids)
	if err != nil {
		return fmt.Errorf("dedupe: item sides: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s Side
		var slug string
		if err := rows.Scan(&s.ID, &s.Title, &s.Where, &slug, &s.Category, &s.Body, &s.Notes, &s.Status); err != nil {
			return fmt.Errorf("dedupe: item sides: %w", err)
		}
		s.Link = "/paths/" + slug
		into[s.ID] = s
	}
	return rows.Err()
}

func Count(ctx context.Context, db DB, userID string, kinds []string) (int, error) {
	var n int
	if err := db.QueryRow(ctx,
		`SELECT count(*) FROM duplicate_candidates dc
		  WHERE dc.user_id = $1 AND dc.status = 'pending' AND dc.kind = ANY($2) AND `+liveSQL,
		userID, kinds).Scan(&n); err != nil {
		return 0, fmt.Errorf("dedupe.Count: %w", err)
	}
	return n, nil
}

type pair struct {
	Kind, A, B, Status string
}

func lockCandidate(ctx context.Context, tx pgx.Tx, userID, id string) (pair, error) {
	if _, err := uuid.Parse(id); err != nil {
		return pair{}, ErrCandidateNotFound
	}
	var p pair
	err := tx.QueryRow(ctx,
		`SELECT kind, a_id, b_id, status FROM duplicate_candidates WHERE id = $1 AND user_id = $2 FOR UPDATE`,
		id, userID).Scan(&p.Kind, &p.A, &p.B, &p.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return pair{}, ErrCandidateNotFound
	}
	if err != nil {
		return pair{}, fmt.Errorf("dedupe: lock candidate: %w", err)
	}
	return p, nil
}

func Dismiss(ctx context.Context, db DB, userID, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrCandidateNotFound
	}
	tag, err := db.Exec(ctx,
		`UPDATE duplicate_candidates SET status = 'dismissed', decided_at = now()
		  WHERE id = $1 AND user_id = $2 AND status = 'pending'`, id, userID)
	if err != nil {
		return fmt.Errorf("dedupe.Dismiss: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCandidateNotFound
	}
	return nil
}
