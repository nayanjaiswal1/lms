package paths

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/usertz"
)

// Querier is the read surface TodayAndOverdue needs; *pgxpool.Pool and pgx.Tx both satisfy it.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// PlanItem is one scheduled item of a tracked path as the user sees it today.
type PlanItem struct {
	ItemID    string `json:"item_id"`
	TopicTag  string `json:"topic_tag"`
	Title     string `json:"title"`
	Cue       string `json:"cue,omitempty"`
	Minutes   *int   `json:"estimated_minutes,omitempty"`
	Skill     string `json:"skill,omitempty"` // free text from item metadata; never an enum
	DayOffset int    `json:"day_offset"`
	Done      bool   `json:"done"`
	Notes     string `json:"notes,omitempty"` // the user's own item notes as plain text
}

// DayPlan is one tracked path's plan for the user's local date: items scheduled for today (done or not) and
// earlier items still open ("carried over" - a missed day never resets anything, it just rolls forward).
type DayPlan struct {
	PathID      string     `json:"path_id"`
	PathSlug    string     `json:"path_slug"`
	PathTitle   string     `json:"path_title"`
	Day         int        `json:"day"` // 1-based day number counted from started_on in the user's timezone
	LocalDate   string     `json:"local_date"`
	Today       []PlanItem `json:"today"`
	CarriedOver []PlanItem `json:"carried_over"`
}

// Open counts the not-done items in today and carried-over.
func (d DayPlan) Open() (today, carried int) {
	for _, it := range d.Today {
		if !it.Done {
			today++
		}
	}
	return today, len(d.CarriedOver)
}

// TodayAndOverdue is the single source for "what is due now": for every path userID tracks with a start date
// (system paths or paths of orgID; empty orgID means any org), the items due on the user's local date for now
// plus overdue not-done ones. Paths with nothing scheduled are omitted. Reminders, the digest and MCP use it.
func TodayAndOverdue(ctx context.Context, q Querier, orgID, userID string, now time.Time) ([]DayPlan, error) {
	loc, err := usertz.Location(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("paths: today plan: %w", err)
	}
	return dayPlansIn(ctx, q, orgID, userID, "", now.In(loc).Format(time.DateOnly))
}

// dayPlansIn is TodayAndOverdue for an already-resolved local date, optionally narrowed to one path.
func dayPlansIn(ctx context.Context, q Querier, orgID, userID, pathID, localDate string) ([]DayPlan, error) {
	rows, err := q.Query(ctx,
		`SELECT p.id::text, p.slug, p.name, ($3::date - up.started_on) + 1,
		        si.id::text, si.topic_tag, si.title, COALESCE(si.cue_text, ''), si.estimated_minutes,
		        COALESCE(si.metadata->>'skill', ''), si.day_offset, COALESCE(upp.status, 'todo') = 'done',
		        COALESCE(upp.notes::text, '')
		   FROM user_paths up
		   JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL
		   JOIN path_items si ON si.path_id = p.id AND si.day_offset IS NOT NULL
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = up.user_id
		  WHERE up.user_id = $1 AND up.started_on IS NOT NULL
		    AND ($2::uuid IS NULL OR p.org_id IS NULL OR p.org_id = $2::uuid)
		    AND ($4::uuid IS NULL OR p.id = $4::uuid)
		    AND si.day_offset <= $3::date - up.started_on
		    AND (si.day_offset = $3::date - up.started_on OR COALESCE(upp.status, 'todo') <> 'done')
		  ORDER BY p.name, p.id, si.day_offset, si.order_index`,
		userID, nullable(orgID), localDate, nullable(pathID))
	if err != nil {
		return nil, fmt.Errorf("paths: today plan: %w", err)
	}
	defer rows.Close()
	plans := []DayPlan{}
	idx := map[string]int{}
	for rows.Next() {
		var d DayPlan
		var it PlanItem
		var notes string
		if err := rows.Scan(&d.PathID, &d.PathSlug, &d.PathTitle, &d.Day, &it.ItemID, &it.TopicTag, &it.Title, &it.Cue,
			&it.Minutes, &it.Skill, &it.DayOffset, &it.Done, &notes); err != nil {
			return nil, fmt.Errorf("paths: scan today plan: %w", err)
		}
		it.Notes = tiptapText(notes)
		i, ok := idx[d.PathID]
		if !ok {
			d.LocalDate, d.Today, d.CarriedOver = localDate, []PlanItem{}, []PlanItem{}
			plans = append(plans, d)
			i = len(plans) - 1
			idx[d.PathID] = i
		}
		if it.DayOffset == plans[i].Day-1 {
			plans[i].Today = append(plans[i].Today, it)
		} else {
			plans[i].CarriedOver = append(plans[i].CarriedOver, it)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: today plan rows: %w", err)
	}
	return plans, nil
}

// tiptapText flattens TipTap JSON (the item notes format) to its text, one line per block; "" when empty or
// not TipTap.
func tiptapText(raw string) string {
	if raw == "" || raw == "null" {
		return ""
	}
	var root any
	if json.Unmarshal([]byte(raw), &root) != nil {
		return ""
	}
	var sb strings.Builder
	var walk func(n any)
	walk = func(n any) {
		m, ok := n.(map[string]any)
		if !ok {
			return
		}
		if t, ok := m["text"].(string); ok {
			sb.WriteString(t)
		}
		kids, _ := m["content"].([]any)
		for _, k := range kids {
			walk(k)
		}
		if t, _ := m["type"].(string); t == "paragraph" || t == "heading" || t == "listItem" {
			sb.WriteByte('\n')
		}
	}
	walk(root)
	return strings.TrimSpace(sb.String())
}
