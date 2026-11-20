package weeklyrecap

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/paths"
)

// Stat is one activity kind's count for the week next to the same-length span
// before it, so "11 quizzes" can be read as better or worse than last week.
type Stat struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Count    int    `json:"count"`
	Previous int    `json:"previous"`
}

// Recap is one user's week: the single shape the email and the
// GET /api/me/weekly-recap page both render.
type Recap struct {
	Week     string              `json:"week"`
	PrevWeek string              `json:"prev_week"`
	NextWeek string              `json:"next_week"` // empty for the running week
	Start    time.Time           `json:"start"`
	End      time.Time           `json:"end"`
	Stats    []Stat              `json:"stats"`
	Streaks  []HabitStreak       `json:"streaks"`
	Paths    []paths.WeekSummary `json:"paths"`
}

// HasContent reports whether a recap is worth sending: any activity in the
// window or any active streak.
func (r Recap) HasContent() bool {
	return len(r.Streaks) > 0 || len(r.Paths) > 0 || len(r.Stats) > 0
}

// Service builds recaps from the activity, habit and path stores.
type Service struct {
	activity *activity.Repo
	habits   *habit.Repo
	paths    *paths.Repo
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{activity: activity.NewRepo(pool), habits: habit.NewRepo(pool), paths: paths.NewRepo(pool)}
}

// Build assembles the recap for the ISO week named by key as seen at now.
// Path summaries are a live view of the user's current plan, so they are only
// included for the running week.
func (s *Service) Build(ctx context.Context, userID, orgID, key string, now time.Time) (Recap, error) {
	start, err := WeekStart(key)
	if err != nil {
		return Recap{}, err
	}
	now = now.UTC()
	from, to, prevFrom := Window(start, now)
	if !from.Before(to) {
		return Recap{}, fmt.Errorf("weeklyrecap: week %s has not started", key)
	}
	running := to.Equal(now)

	counts, err := s.activity.CountByKind(ctx, userID, orgID, from, to)
	if err != nil {
		return Recap{}, fmt.Errorf("weeklyrecap: counts: %w", err)
	}
	// Like-for-like: a part-way week is compared with the same part of the last one.
	prev, err := s.activity.CountByKind(ctx, userID, orgID, prevFrom, prevFrom.Add(to.Sub(from)))
	if err != nil {
		return Recap{}, fmt.Errorf("weeklyrecap: previous counts: %w", err)
	}

	today := to.Add(-time.Nanosecond).Truncate(24 * time.Hour)
	habits, completions, err := s.habits.ListForRange(ctx, userID, today.AddDate(0, 0, -MaxStreakLookbackDays), today)
	if err != nil {
		return Recap{}, fmt.Errorf("weeklyrecap: habits: %w", err)
	}

	out := Recap{
		Week:     key,
		PrevWeek: WeekKey(prevFrom),
		Start:    from,
		End:      to,
		Stats:    stats(counts, prev),
		Streaks:  Streaks(habits, completions, today),
		Paths:    []paths.WeekSummary{},
	}
	if !running {
		out.NextWeek = WeekKey(start.Add(weekDuration))
		return out, nil
	}
	if out.Paths, err = s.paths.WeekSummaries(ctx, orgID, userID, now); err != nil {
		return Recap{}, fmt.Errorf("weeklyrecap: path weeks: %w", err)
	}
	return out, nil
}

// stats lists the shown kinds that had activity this week, in display order.
func stats(counts, prev map[string]int) []Stat {
	out := []Stat{}
	for _, o := range kindOrder {
		if counts[o.Kind] > 0 {
			out = append(out, Stat{Kind: o.Kind, Label: o.Label, Count: counts[o.Kind], Previous: prev[o.Kind]})
		}
	}
	return out
}
