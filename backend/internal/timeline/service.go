// Package timeline builds the learner's compact daily feed: calendar events
// (interviews, deadlines, study blocks), due revision cards and recent concept
// activity, merged by time and capped to a token budget so an AI client can read
// it in one call. It owns no table; every source is read user-scoped.
package timeline

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/knowledge"
)

// ErrInvalid marks a bad request parameter (kind, from/to).
var ErrInvalid = errors.New("timeline: invalid request")

// Item types in the feed.
const (
	TypeEvent    = "event"
	TypeRevision = "revision"
	TypeSection  = "section"
	TypeAttempt  = "attempt"
)

// typePriority orders what the token cap keeps first (lower is kept first).
var typePriority = map[string]int{TypeEvent: 0, TypeRevision: 1, TypeSection: 2, TypeAttempt: 3}

const (
	// MaxTokens is the token budget of one feed, the same cap as a session plan.
	MaxTokens = knowledge.MaxContextTokens
	// maxPerSource bounds each SQL source before the token cap applies.
	maxPerSource  = 50
	defaultBefore = 7 * 24 * time.Hour
	defaultAfter  = 14 * 24 * time.Hour
)

// Item is one line of the feed. Kind/Status/Company/Round are set on events only.
type Item struct {
	At      time.Time `json:"at"`
	Type    string    `json:"type"`
	ID      string    `json:"id,omitempty"`
	Title   string    `json:"title"`
	Kind    string    `json:"kind,omitempty"`
	Status  string    `json:"status,omitempty"`
	Company string    `json:"company,omitempty"`
	Round   string    `json:"round,omitempty"`
	Detail  string    `json:"detail,omitempty"`
}

// Feed is the response: items by time ascending, Truncated when the cap dropped some.
type Feed struct {
	Items     []Item `json:"items"`
	Truncated bool   `json:"truncated"`
}

// Service reads the timeline sources.
type Service struct {
	pool *pgxpool.Pool
	cal  *calendar.Service
	know *knowledge.Service
}

// New wires the timeline over the shared calendar service; know gates the
// notebook sources (sections, attempts) behind the knowledge feature.
func New(pool *pgxpool.Pool, cal *calendar.Service, know *knowledge.Service) *Service {
	return &Service{pool: pool, cal: cal, know: know}
}

type loader func(ctx context.Context, userID string, from, to time.Time) ([]Item, error)

// Get returns the feed for [from, to] (zero values default to the last 7 and next
// 14 days). A non-empty kind keeps only calendar events of that kind.
func (s *Service) Get(ctx context.Context, orgID, userID string, from, to time.Time, kind string) (Feed, error) {
	if kind != "" && !calendar.IsValidKind(kind) {
		return Feed{}, fmt.Errorf("%w: kind must be one of interview, deadline, study, other", ErrInvalid)
	}
	now := time.Now().UTC()
	if from.IsZero() {
		from = now.Add(-defaultBefore)
	}
	if to.IsZero() {
		to = now.Add(defaultAfter)
	}
	if !to.After(from) {
		return Feed{}, fmt.Errorf("%w: to must be after from", ErrInvalid)
	}

	events, err := s.cal.ListRange(ctx, orgID, userID, from, to)
	if err != nil {
		return Feed{}, fmt.Errorf("timeline: events: %w", err)
	}
	items := make([]Item, 0, len(events))
	for _, e := range events {
		if kind == "" || e.Kind == kind {
			items = append(items, eventItem(e))
		}
	}
	if kind == "" {
		// ponytail: path-item revisions (paths.Repo.DueRevisions) are not merged; only card revisions from srs_items.
		loaders := []loader{s.revisions}
		on, err := s.know.Enabled(ctx, userID)
		if err != nil {
			return Feed{}, fmt.Errorf("timeline: knowledge gate: %w", err)
		}
		if on {
			loaders = append(loaders, s.sections, s.attempts)
		}
		for _, load := range loaders {
			got, err := load(ctx, userID, from, to)
			if err != nil {
				return Feed{}, err
			}
			items = append(items, got...)
		}
	}
	return Merge(items, now, MaxTokens), nil
}

func eventItem(e calendar.Event) Item {
	it := Item{At: e.StartsAt, Type: TypeEvent, ID: e.ID, Title: e.Title, Kind: e.Kind, Status: e.Status}
	if e.Company != nil {
		it.Company = *e.Company
	}
	if e.Round != nil {
		it.Round = *e.Round
	}
	return it
}

// Merge keeps the items nearest to now within maxTokens (events first, then
// revisions, sections, attempts) and returns them by time ascending, never nil.
func Merge(items []Item, now time.Time, maxTokens int) Feed {
	ranked := append([]Item(nil), items...)
	sort.SliceStable(ranked, func(i, j int) bool {
		pi, pj := typePriority[ranked[i].Type], typePriority[ranked[j].Type]
		if pi != pj {
			return pi < pj
		}
		return absDur(ranked[i].At.Sub(now)) < absDur(ranked[j].At.Sub(now))
	})
	kept := make([]Item, 0, len(ranked))
	used := knowledge.EstimateTokens(Feed{Items: []Item{}})
	for _, it := range ranked {
		cost := knowledge.EstimateTokens(it) + 1 // the separating comma
		if used+cost > maxTokens {
			break
		}
		used += cost
		kept = append(kept, it)
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].At.Before(kept[j].At) })
	return Feed{Items: kept, Truncated: len(kept) < len(items)}
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// revisions lists the user's cards due by `to`, newest-due first so the cap keeps
// the cards due in or just before the window; an overdue card shows at the window
// start. srs_items has no suspended/archived flag, so there is nothing to exclude.
func (s *Service) revisions(ctx context.Context, userID string, from, to time.Time) ([]Item, error) {
	return s.query(ctx, "due revisions",
		`SELECT id, front, source_type, GREATEST(due_at, $2::timestamptz) FROM srs_items
		 WHERE user_id = $1 AND subject_type = 'card' AND due_at <= $3
		 ORDER BY due_at DESC LIMIT $4`, TypeRevision, userID, from, to,
		func(it *Item) []any { return []any{&it.ID, &it.Title, &it.Detail, &it.At} })
}

// sections lists the notebook sections the user's AI saved in the window.
func (s *Service) sections(ctx context.Context, userID string, from, to time.Time) ([]Item, error) {
	return s.query(ctx, "sections",
		`SELECT id, title, kind, concept_key, created_at FROM concept_sections
		 WHERE user_id = $1 AND created_at >= $2 AND created_at <= $3
		 ORDER BY created_at DESC LIMIT $4`, TypeSection, userID, from, to,
		func(it *Item) []any { return []any{&it.ID, &it.Title, &it.Kind, &it.Detail, &it.At} })
}

// attempts lists the user's live concept attempts (voided ones are retractions) in the window.
func (s *Service) attempts(ctx context.Context, userID string, from, to time.Time) ([]Item, error) {
	return s.query(ctx, "attempts",
		`SELECT id, concept_key, outcome, point_key, occurred_at FROM concept_attempts
		 WHERE user_id = $1 AND voided_at IS NULL AND occurred_at >= $2 AND occurred_at <= $3
		 ORDER BY occurred_at DESC LIMIT $4`, TypeAttempt, userID, from, to,
		func(it *Item) []any { return []any{&it.ID, &it.Title, &it.Status, &it.Detail, &it.At} })
}

// query runs one source query ($1 user, $2 from, $3 to, $4 limit) and scans each row into an Item.
func (s *Service) query(ctx context.Context, what, sql, typ, userID string, from, to time.Time, dest func(*Item) []any) ([]Item, error) {
	rows, err := s.pool.Query(ctx, sql, userID, from, to, maxPerSource)
	if err != nil {
		return nil, fmt.Errorf("timeline: %s: %w", what, err)
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		it := Item{Type: typ}
		if err := rows.Scan(dest(&it)...); err != nil {
			return nil, fmt.Errorf("timeline: scan %s: %w", what, err)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
