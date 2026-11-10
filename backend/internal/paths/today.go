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

// DayPlan is one tracked path's plan for the user's local date: the items of the day they are on (done or
// not) and items left open on days they moved on from ("carried over"). The day only advances as items are
// finished, so Paused is set while that day is waiting; see day.go.
type DayPlan struct {
	PathID      string     `json:"path_id"`
	PathSlug    string     `json:"path_slug"`
	PathTitle   string     `json:"path_title"`
	Day         int        `json:"day"` // 1-based day the user is on
	LocalDate   string     `json:"local_date"`
	Paused      bool       `json:"paused"`
	PausedSince *string    `json:"paused_since"` // "YYYY-MM-DD", set while Paused
	DaysBehind  int        `json:"days_behind"`  // calendar days elapsed since started_on beyond Day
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
// (system paths or paths of orgID; empty orgID means any org), the items of the day they are on for the user's
// local date plus open ones from days they moved on from. Paths with nothing to show are omitted. Reminders,
// the digest and MCP use it.
func TodayAndOverdue(ctx context.Context, q Querier, orgID, userID string, now time.Time) ([]DayPlan, error) {
	loc, err := usertz.Location(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("paths: today plan: %w", err)
	}
	return dayPlansIn(ctx, q, orgID, userID, "", now.In(loc))
}

// dayPlansIn is TodayAndOverdue for a time already in the user's timezone, optionally narrowed to one path.
func dayPlansIn(ctx context.Context, q Querier, orgID, userID, pathID string, now time.Time) ([]DayPlan, error) {
	var only []string
	if pathID != "" {
		only = []string{pathID}
	}
	days, err := loadDays(ctx, q, orgID, userID, only, now, false)
	if err != nil {
		return nil, err
	}
	today := dateOf(now)
	var ids []string
	var curs []int
	for _, d := range days {
		if !d.State.Since.After(today) {
			ids, curs = append(ids, d.PathID), append(curs, d.State.Cur)
		}
	}
	items, err := planItems(ctx, q, userID, ids, curs)
	if err != nil {
		return nil, err
	}
	plans := []DayPlan{}
	for _, d := range days {
		its := items[d.PathID]
		if len(its) == 0 {
			continue
		}
		p := DayPlan{
			PathID: d.PathID, PathSlug: d.Slug, PathTitle: d.Name, Day: d.State.Cur + 1,
			LocalDate: now.Format(time.DateOnly), Paused: d.State.Paused, DaysBehind: d.State.DaysBehind,
			Today: []PlanItem{}, CarriedOver: []PlanItem{},
		}
		if d.State.Paused {
			since := d.State.PausedSince.Format(time.DateOnly)
			p.PausedSince = &since
		}
		for _, it := range its {
			if it.DayOffset == d.State.Cur {
				p.Today = append(p.Today, it)
			} else {
				p.CarriedOver = append(p.CarriedOver, it)
			}
		}
		plans = append(plans, p)
	}
	return plans, nil
}

// planItems reads, per path, the items on its current day (curs[i] for ids[i]) and the open ones before it.
func planItems(ctx context.Context, q Querier, userID string, ids []string, curs []int) (map[string][]PlanItem, error) {
	out := map[string][]PlanItem{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx,
		`SELECT t.path_id::text, si.id::text, si.topic_tag, si.title, COALESCE(si.cue_text, ''), si.estimated_minutes,
		        COALESCE(si.metadata->>'skill', ''), si.day_offset, COALESCE(upp.status, 'todo') IN ('done', 'revisit'),
		        COALESCE(upp.notes::text, '')
		   FROM unnest($2::uuid[], $3::int[]) AS t(path_id, cur)
		   JOIN path_items si ON si.path_id = t.path_id AND si.day_offset IS NOT NULL AND si.day_offset <= t.cur
		   LEFT JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $1
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $1 AND NOT `+hiddenOnSheetSQL+`
		  WHERE si.day_offset = t.cur OR COALESCE(upp.status, 'todo') NOT IN ('done', 'revisit')
		  ORDER BY t.path_id, si.day_offset, si.order_index`, userID, ids, curs)
	if err != nil {
		return nil, fmt.Errorf("paths: today plan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pathID, notes string
		var it PlanItem
		if err := rows.Scan(&pathID, &it.ItemID, &it.TopicTag, &it.Title, &it.Cue, &it.Minutes, &it.Skill, &it.DayOffset, &it.Done, &notes); err != nil {
			return nil, fmt.Errorf("paths: scan today plan: %w", err)
		}
		it.Notes = tiptapText(notes)
		out[pathID] = append(out[pathID], it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: today plan rows: %w", err)
	}
	return out, nil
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
