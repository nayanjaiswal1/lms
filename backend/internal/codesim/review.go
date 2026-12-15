package codesim

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	StatusOpen      = "open"
	StatusDismissed = "dismissed"
	StatusConfirmed = "confirmed"
)

var (
	ErrFlagNotFound = errors.New("codesim: flag not found")
	ErrBadStatus    = errors.New("codesim: unknown status")
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

type Flag struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	Score         float64    `json:"score"`
	CreatedAt     time.Time  `json:"created_at"`
	Matches       int        `json:"matches"`
	UserID        string     `json:"user_id"`
	UserName      string     `json:"user_name"`
	Source        string     `json:"source"`
	QuestionTitle string     `json:"question_title"`
	ContextTitle  string     `json:"context_title"`
	ReviewedBy    *string    `json:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time `json:"reviewed_at,omitempty"`
}

type Answer struct {
	UserID      string    `json:"user_id"`
	UserName    string    `json:"user_name"`
	Language    string    `json:"language"`
	Code        string    `json:"code"`
	Score       float64   `json:"score"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type FlagDetail struct {
	Flag
	Subject Answer   `json:"subject"`
	Matched []Answer `json:"matched"`
}

const flagColumns = `f.id, f.status, f.score, f.created_at, cardinality(f.matched_fingerprint_ids),
	d.user_id, d.user_name, d.source, d.question_title, d.context_title, r.name, f.reviewed_at`

func scanFlag(row pgx.Row, f *Flag, extra ...any) error {
	var score float32
	dest := append([]any{&f.ID, &f.Status, &score, &f.CreatedAt, &f.Matches,
		&f.UserID, &f.UserName, &f.Source, &f.QuestionTitle, &f.ContextTitle, &f.ReviewedBy, &f.ReviewedAt}, extra...)
	if err := row.Scan(dest...); err != nil {
		return err
	}
	f.Score = float64(score)
	return nil
}

func ValidStatus(s string) bool {
	return s == StatusOpen || s == StatusDismissed || s == StatusConfirmed
}

func (s *Service) List(ctx context.Context, orgID, status string, p pagination.Params) (pagination.Page[Flag], error) {
	if !ValidStatus(status) {
		return pagination.Page[Flag]{}, ErrBadStatus
	}
	var afterID *string
	if p.AfterID != "" {
		afterID = &p.AfterID
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+flagColumns+`
		   FROM similarity_flags f
		   JOIN code_fingerprint_details d ON d.id = f.fingerprint_id
		   LEFT JOIN users r ON r.id = f.reviewed_by
		  WHERE f.org_id = $1 AND f.status = $2
		    AND ($3::timestamptz IS NULL OR (f.created_at, f.id) < ($3, $4::uuid))
		  ORDER BY f.created_at DESC, f.id DESC LIMIT $5`,
		orgID, status, p.After, afterID, p.Fetch())
	if err != nil {
		return pagination.Page[Flag]{}, fmt.Errorf("codesim.List: %w", err)
	}
	defer rows.Close()
	out := []Flag{}
	for rows.Next() {
		var f Flag
		if err := scanFlag(rows, &f); err != nil {
			return pagination.Page[Flag]{}, fmt.Errorf("codesim.List: scan: %w", err)
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return pagination.Page[Flag]{}, fmt.Errorf("codesim.List: rows: %w", err)
	}
	return pagination.NewPage(out, p, func(f Flag) (time.Time, string) { return f.CreatedAt, f.ID }), nil
}

func (s *Service) Get(ctx context.Context, orgID, flagID string) (FlagDetail, error) {
	if _, err := uuid.Parse(flagID); err != nil {
		return FlagDetail{}, ErrFlagNotFound
	}
	var d FlagDetail
	var shingles []int64
	var matchedIDs []string
	err := scanFlag(s.pool.QueryRow(ctx,
		`SELECT `+flagColumns+`, d.language, d.source_code, d.created_at, d.shingles, f.matched_fingerprint_ids
		   FROM similarity_flags f
		   JOIN code_fingerprint_details d ON d.id = f.fingerprint_id
		   LEFT JOIN users r ON r.id = f.reviewed_by
		  WHERE f.org_id = $1 AND f.id = $2`, orgID, flagID),
		&d.Flag, &d.Subject.Language, &d.Subject.Code, &d.Subject.SubmittedAt, &shingles, &matchedIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		return FlagDetail{}, ErrFlagNotFound
	}
	if err != nil {
		return FlagDetail{}, fmt.Errorf("codesim.Get: %w", err)
	}
	d.Subject.UserID, d.Subject.UserName, d.Subject.Score = d.UserID, d.UserName, 1
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, user_name, language, source_code, created_at, shingles
		   FROM code_fingerprint_details WHERE org_id = $1 AND id = ANY($2::uuid[])`, orgID, matchedIDs)
	if err != nil {
		return FlagDetail{}, fmt.Errorf("codesim.Get: matches: %w", err)
	}
	defer rows.Close()
	d.Matched = []Answer{}
	for rows.Next() {
		var a Answer
		var other []int64
		if err := rows.Scan(&a.UserID, &a.UserName, &a.Language, &a.Code, &a.SubmittedAt, &other); err != nil {
			return FlagDetail{}, fmt.Errorf("codesim.Get: scan match: %w", err)
		}
		a.Score = Jaccard(shingles, other)
		d.Matched = append(d.Matched, a)
	}
	if err := rows.Err(); err != nil {
		return FlagDetail{}, fmt.Errorf("codesim.Get: matches rows: %w", err)
	}
	slices.SortFunc(d.Matched, func(a, b Answer) int { return cmpDesc(a.Score, b.Score) })
	return d, nil
}

func (s *Service) Review(ctx context.Context, orgID, actorID, flagID, status string) error {
	if !ValidStatus(status) {
		return ErrBadStatus
	}
	if _, err := uuid.Parse(flagID); err != nil {
		return ErrFlagNotFound
	}
	tag, err := s.pool.Exec(ctx,
		`WITH prev AS (SELECT status FROM similarity_flags WHERE org_id = $1 AND id = $2 FOR UPDATE),
		 saved AS (
		   UPDATE similarity_flags
		      SET status = $3,
		          reviewed_by = CASE WHEN $3 = 'open' THEN NULL ELSE $4::uuid END,
		          reviewed_at = CASE WHEN $3 = 'open' THEN NULL ELSE now() END
		    WHERE org_id = $1 AND id = $2
		   RETURNING id)
		 INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state, created_at)
		 SELECT $1, $4::uuid, 'similarity_flag.review', 'similarity_flag', saved.id,
		        jsonb_build_object('status', (SELECT status FROM prev)), jsonb_build_object('status', $3::text), now()
		   FROM saved`,
		orgID, flagID, status, actorID)
	if err != nil {
		return fmt.Errorf("codesim.Review: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrFlagNotFound
	}
	return nil
}
