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

type Stat struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Count    int    `json:"count"`
	Previous int    `json:"previous"`
}

type Recap struct {
	Week     string              `json:"week"`
	PrevWeek string              `json:"prev_week"`
	NextWeek string              `json:"next_week"`
	Start    time.Time           `json:"start"`
	End      time.Time           `json:"end"`
	Stats    []Stat              `json:"stats"`
	Streaks  []HabitStreak       `json:"streaks"`
	Paths    []paths.WeekSummary `json:"paths"`
}

func (r Recap) HasContent() bool {
	return len(r.Streaks) > 0 || len(r.Paths) > 0 || len(r.Stats) > 0
}

type Service struct {
	activity *activity.Repo
	habits   *habit.Repo
	paths    *paths.Repo
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{activity: activity.NewRepo(pool), habits: habit.NewRepo(pool), paths: paths.NewRepo(pool)}
}

func (s *Service) Build(ctx context.Context, userID, orgID, key string, now time.Time) (Recap, error) {
	p, err := weekPeriod(key)
	if err != nil {
		return Recap{}, err
	}
	b, err := s.build(ctx, userID, orgID, p, now.UTC())
	if err != nil {
		return Recap{}, err
	}
	out := Recap{Week: p.key, PrevWeek: p.prev, NextWeek: b.next, Start: p.start, End: b.end, Stats: b.stats, Streaks: b.streaks, Paths: []paths.WeekSummary{}}
	if !b.running {
		return out, nil
	}
	if out.Paths, err = s.paths.WeekSummaries(ctx, orgID, userID, now.UTC()); err != nil {
		return Recap{}, fmt.Errorf("weeklyrecap: path weeks: %w", err)
	}
	return out, nil
}

func (s *Service) BuildMonth(ctx context.Context, userID, orgID, key string, now time.Time) (MonthRecap, error) {
	p, err := monthPeriod(key)
	if err != nil {
		return MonthRecap{}, err
	}
	b, err := s.build(ctx, userID, orgID, p, now.UTC())
	if err != nil {
		return MonthRecap{}, err
	}
	return MonthRecap{Month: p.key, PrevMonth: p.prev, NextMonth: b.next, Start: p.start, End: b.end, Stats: b.stats, Streaks: b.streaks}, nil
}

type built struct {
	end     time.Time
	next    string
	running bool
	stats   []Stat
	streaks []HabitStreak
}

func (s *Service) build(ctx context.Context, userID, orgID string, p period, now time.Time) (built, error) {
	to, prevTo, running := p.window(now)
	if !p.start.Before(to) {
		return built{}, fmt.Errorf("weeklyrecap: %s has not started", p.key)
	}
	counts, err := s.activity.CountByKind(ctx, userID, orgID, p.start, to)
	if err != nil {
		return built{}, fmt.Errorf("weeklyrecap: counts: %w", err)
	}
	prev, err := s.activity.CountByKind(ctx, userID, orgID, p.prevStart, prevTo)
	if err != nil {
		return built{}, fmt.Errorf("weeklyrecap: previous counts: %w", err)
	}
	today := to.Add(-time.Nanosecond).Truncate(24 * time.Hour)
	habits, completions, err := s.habits.ListForRange(ctx, userID, today.AddDate(0, 0, -MaxStreakLookbackDays), today)
	if err != nil {
		return built{}, fmt.Errorf("weeklyrecap: habits: %w", err)
	}
	b := built{end: to, running: running, stats: stats(counts, prev), streaks: Streaks(habits, completions, today)}
	if !running {
		b.next = p.next
	}
	return b, nil
}

func stats(counts, prev map[string]int) []Stat {
	out := []Stat{}
	for _, o := range kindOrder {
		if counts[o.Kind] > 0 {
			out = append(out, Stat{Kind: o.Kind, Label: o.Label, Count: counts[o.Kind], Previous: prev[o.Kind]})
		}
	}
	return out
}
