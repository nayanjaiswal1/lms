package paths

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/topics"
	"github.com/mindforge/backend/internal/usertz"
)

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type PlanItem struct {
	ItemID    string `json:"item_id"`
	TopicTag  string `json:"topic_tag"`
	Title     string `json:"title"`
	Cue       string `json:"cue,omitempty"`
	Minutes   *int   `json:"estimated_minutes,omitempty"`
	Skill     string `json:"skill,omitempty"`
	Section   string `json:"section,omitempty"`
	DayOffset int    `json:"day_offset"`
	Done      bool   `json:"done"`
	Notes     string `json:"notes,omitempty"`
}

type DayPlan struct {
	PathID      string     `json:"path_id"`
	PathSlug    string     `json:"path_slug"`
	PathTitle   string     `json:"path_title"`
	Day         int        `json:"day"`
	LocalDate   string     `json:"local_date"`
	Paused      bool       `json:"paused"`
	PausedSince *string    `json:"paused_since"`
	DaysBehind  int        `json:"days_behind"`
	Today       []PlanItem `json:"today"`
	CarriedOver []PlanItem `json:"carried_over"`
}

func (d DayPlan) Open() (today, carried int) {
	for _, it := range d.Today {
		if !it.Done {
			today++
		}
	}
	return today, len(d.CarriedOver)
}

func TodayAndOverdue(ctx context.Context, q Querier, orgID, userID string, now time.Time) ([]DayPlan, error) {
	loc, err := usertz.Location(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("paths: today plan: %w", err)
	}
	return dayPlansIn(ctx, q, orgID, userID, "", now.In(loc))
}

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

func planItems(ctx context.Context, q Querier, userID string, ids []string, curs []int) (map[string][]PlanItem, error) {
	out := map[string][]PlanItem{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx,
		`SELECT t.path_id::text, si.id::text, si.topic_key, si.title, COALESCE(si.cue_text, ''), si.estimated_minutes,
		        COALESCE(si.metadata->>'skill', ''), array_to_string(si.group_path, ' / '), si.day_offset, `+solvedSQL+`,
		        COALESCE(`+topics.PathNoteSQL("$1", "si.topic_key")+`, '')
		   FROM unnest($2::uuid[], $3::int[]) AS t(path_id, cur)
		   JOIN path_items si ON si.path_id = t.path_id AND si.day_offset IS NOT NULL AND si.day_offset <= t.cur
		   `+topicJoinSQL("$1")+`
		  WHERE si.day_offset = t.cur OR NOT `+solvedSQL+`
		  ORDER BY t.path_id, si.day_offset, si.order_index`, userID, ids, curs)
	if err != nil {
		return nil, fmt.Errorf("paths: today plan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pathID, notes string
		var it PlanItem
		if err := rows.Scan(&pathID, &it.ItemID, &it.TopicTag, &it.Title, &it.Cue, &it.Minutes, &it.Skill, &it.Section, &it.DayOffset, &it.Done, &notes); err != nil {
			return nil, fmt.Errorf("paths: scan today plan: %w", err)
		}
		it.Notes = strings.TrimSpace(notes)
		out[pathID] = append(out[pathID], it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: today plan rows: %w", err)
	}
	return out, nil
}
