package digest

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/tasks"
)

const emailSendHandler = "email.send"

const nextTasksLimit = 10

type Repo struct {
	pool     *pgxpool.Pool
	activity *activity.Repo
	paths    *paths.Repo
	srs      *srs.Repo
	calendar *calendar.Repo
	tasks    *tasks.Repo
	habits   *habit.Repo
	mistakes *mistakes.Repo
	know     *knowledge.Service
	journal  *entries.Repo
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{
		pool: pool, activity: activity.NewRepo(pool), paths: paths.NewRepo(pool), srs: srs.NewRepo(pool),
		calendar: calendar.NewRepo(pool), tasks: tasks.NewRepo(pool), habits: habit.NewRepo(pool), mistakes: mistakes.NewRepo(pool), know: knowledge.NewService(pool), journal: entries.NewRepo(pool),
	}
}

func (r *Repo) AnchorDate(ctx context.Context, userID string) (time.Time, error) {
	var anchor *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT MIN(digest_date) FROM revision_digests WHERE user_id = $1`, userID,
	).Scan(&anchor)
	if err != nil {
		return time.Time{}, fmt.Errorf("digest: anchor date: %w", err)
	}
	if anchor == nil {
		return time.Time{}, nil
	}
	return *anchor, nil
}

func (r *Repo) AlreadySent(ctx context.Context, userID string, digestDate time.Time) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM revision_digests WHERE user_id = $1 AND digest_date = $2)`,
		userID, digestDate.Format("2006-01-02"),
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("digest: already sent: %w", err)
	}
	return exists, nil
}

func (r *Repo) MonthlyCostUSD(ctx context.Context, userID *string) (float64, error) {
	var total float64
	var err error
	if userID != nil {
		err = r.pool.QueryRow(ctx,
			`SELECT COALESCE(SUM(cost_usd), 0) FROM revision_digests
			  WHERE user_id = $1 AND digest_date >= date_trunc('month', CURRENT_DATE)::date`,
			*userID,
		).Scan(&total)
	} else {
		err = r.pool.QueryRow(ctx,
			`SELECT COALESCE(SUM(cost_usd), 0) FROM revision_digests
			  WHERE digest_date >= date_trunc('month', CURRENT_DATE)::date`,
		).Scan(&total)
	}
	if err != nil {
		return 0, fmt.Errorf("digest: monthly cost: %w", err)
	}
	return total, nil
}

func (r *Repo) HasActivity(ctx context.Context, userID, orgID string, from, to time.Time) (bool, error) {
	entries, err := r.activity.ListWindow(ctx, userID, orgID, from, to, 1)
	if err != nil {
		return false, fmt.Errorf("digest: has activity: %w", err)
	}
	return len(entries) > 0, nil
}

func (r *Repo) GatherSources(ctx context.Context, userID, orgID string, cadences []Cadence, now time.Time, loc *time.Location) (Sources, error) {
	start, end := WindowFor(cadences, now, loc)
	entries, err := r.activity.ListWindow(ctx, userID, orgID, start, end, 200)
	if err != nil {
		return Sources{}, fmt.Errorf("digest: gather activity: %w", err)
	}
	tasks, err := r.paths.NextTasks(ctx, userID, nextTasksLimit)
	if err != nil {
		return Sources{}, fmt.Errorf("digest: gather path tasks: %w", err)
	}
	dueCards, err := r.srs.GetDueCards(ctx, userID)
	if err != nil {
		return Sources{}, fmt.Errorf("digest: gather due cards: %w", err)
	}
	cal, planned, habits, err := r.tomorrowPlan(ctx, userID, orgID, now, loc)
	if err != nil {
		return Sources{}, err
	}
	var streak int
	err = r.pool.QueryRow(ctx, `SELECT current_streak_days FROM user_stats WHERE user_id = $1`, userID).Scan(&streak)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Sources{}, fmt.Errorf("digest: gather streak: %w", err)
	}
	patterns, err := r.gatherMistakes(ctx, userID, now, loc)
	if err != nil {
		return Sources{}, err
	}
	duePoints, err := r.know.DueLabels(ctx, userID)
	if err != nil {
		return Sources{}, fmt.Errorf("digest: gather due points: %w", err)
	}
	fixed, err := r.know.FixedLabels(ctx, userID, maxFixedPoints)
	if err != nil {
		return Sources{}, fmt.Errorf("digest: gather fixed points: %w", err)
	}
	pathDays, err := r.gatherPathDays(ctx, userID, orgID, now)
	if err != nil {
		return Sources{}, err
	}
	recent, err := r.recentRecallIDs(ctx, userID, now, loc)
	if err != nil {
		return Sources{}, err
	}
	return Sources{
		Mistakes: patterns, PathDays: pathDays,
		Activity: entries, NextTasks: tasks, DueCards: dueCards, DuePoints: duePoints, FixedPoints: fixed, RecallCard: pickRecallCard(dueCards, recent, LocalMidnight(now, loc)),
		CalendarTomorrow: cal, TasksTomorrow: planned, Habits: habits, StreakDays: streak,
		Loc: loc, Cadences: cadences, WindowStart: start, WindowEnd: end,
	}, nil
}

func (r *Repo) tomorrowPlan(ctx context.Context, userID, orgID string, now time.Time, loc *time.Location) ([]calendar.Event, []tasks.Task, []HabitDay, error) {
	tomorrowStart := LocalMidnight(now, loc).AddDate(0, 0, 1)
	tomorrowEnd := tomorrowStart.AddDate(0, 0, 1)
	events, err := r.calendar.ListRange(ctx, orgID, userID, tomorrowStart, tomorrowEnd)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("digest: gather calendar: %w", err)
	}
	cal, err := occurrencesIn(events, tomorrowStart, tomorrowEnd)
	if err != nil {
		return nil, nil, nil, err
	}
	planned, err := r.tasks.ListScheduledForDay(ctx, userID, tomorrowStart, tomorrowEnd)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("digest: gather scheduled tasks: %w", err)
	}

	today := dateOnly(now.In(loc))
	habits, completions, err := r.habits.ListForRange(ctx, userID, today, today.AddDate(0, 0, 1))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("digest: gather habits: %w", err)
	}
	todayStr := today.Format("2006-01-02")
	done := make(map[string]bool, len(completions))
	for _, c := range completions {
		if c.PeriodStart == todayStr && c.Count > 0 {
			done[c.HabitID] = true
		}
	}
	days := make([]HabitDay, len(habits))
	for i, h := range habits {
		days[i] = HabitDay{Habit: h, DoneToday: done[h.ID]}
	}
	return cal, planned, days, nil
}

func occurrencesIn(events []calendar.Event, from, to time.Time) ([]calendar.Event, error) {
	var out []calendar.Event
	for _, e := range events {
		if e.RecurrenceRule == nil || *e.RecurrenceRule == "" {
			if !e.StartsAt.Before(from) && e.StartsAt.Before(to) {
				out = append(out, e)
			}
			continue
		}
		occ, err := calendar.ExpandOccurrences(e, from, to)
		if err != nil {
			return nil, fmt.Errorf("digest: expand recurring event: %w", err)
		}
		for _, o := range occ {
			if !o.StartsAt.Before(from) && o.StartsAt.Before(to) {
				out = append(out, o)
			}
		}
	}
	return out, nil
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

const recallRepeatDays = 14

func (r *Repo) recentRecallIDs(ctx context.Context, userID string, now time.Time, loc *time.Location) (map[string]bool, error) {
	since := dateOnly(now.In(loc)).AddDate(0, 0, -recallRepeatDays)
	rows, err := r.pool.Query(ctx,
		`SELECT recall_card_id FROM revision_digests
		  WHERE user_id = $1 AND digest_date >= $2 AND recall_card_id IS NOT NULL`, userID, since)
	if err != nil {
		return nil, fmt.Errorf("digest: recent recall cards: %w", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("digest: scan recall card: %w", err)
		}
		out[id] = true
	}
	return out, rows.Err()
}

func pickRecallCard(due []srs.Card, recent map[string]bool, todayStart time.Time) *srs.Card {
	var pick, first *srs.Card
	for i := range due {
		c := &due[i]
		if recent[c.ID] {
			continue
		}
		if first == nil {
			first = c
		}
		if c.SourceType == srs.SourceAIDaily && !c.CreatedAt.Before(todayStart) &&
			(pick == nil || c.CreatedAt.After(pick.CreatedAt)) {
			pick = c
		}
	}
	if pick == nil {
		pick = first
	}
	return pick
}

func (r *Repo) HasPlanTomorrow(ctx context.Context, userID, orgID string, now time.Time, loc *time.Location) (bool, error) {
	cal, planned, habits, err := r.tomorrowPlan(ctx, userID, orgID, now, loc)
	if err != nil {
		return false, err
	}
	tomorrow := LocalMidnight(now, loc).AddDate(0, 0, 1)
	if len(cal) > 0 || len(planned) > 0 || len(dueHabits(habits, tomorrow.Weekday())) > 0 {
		return true, nil
	}
	tasks, err := r.paths.NextTasks(ctx, userID, 1)
	if err != nil {
		return false, fmt.Errorf("digest: has plan tomorrow: %w", err)
	}
	return len(tasks) > 0, nil
}

func (r *Repo) HasDueCards(ctx context.Context, userID string) (bool, error) {
	cards, err := r.srs.GetDueCards(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("digest: has due cards: %w", err)
	}
	if len(cards) > 0 {
		return true, nil
	}
	points, err := r.know.DueLabels(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("digest: has due points: %w", err)
	}
	return len(points) > 0, nil
}

func (r *Repo) InsertDigest(ctx context.Context, registry *jobs.Registry, d Digest, toEmail, toName, unsubscribeURL string) error {
	var id string
	var model *string
	if d.Model != "" {
		model = &d.Model
	}
	cadenceStrs := make([]string, len(d.Cadences))
	for i, c := range d.Cadences {
		cadenceStrs[i] = string(c)
	}

	err := r.pool.QueryRow(ctx,
		`INSERT INTO revision_digests
		   (user_id, org_id, digest_date, cadences, window_start, window_end,
		    ai_status, model, input_tokens, output_tokens, cost_usd, subject, body, recall_card_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		 ON CONFLICT (user_id, digest_date) DO NOTHING
		 RETURNING id`,
		d.UserID, d.OrgID, d.DigestDate, cadenceStrs, d.WindowStart, d.WindowEnd,
		d.AIStatus, model, d.InputTokens, d.OutputTokens, d.CostUSD, d.Subject, d.Body, d.RecallCardID,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("digest: insert digest: %w", err)
	}

	emailBody, headers := notifications.WithUnsubscribe(d.Body, unsubscribeURL)
	orgID := d.OrgID
	idemKey := fmt.Sprintf("revision_digest_email:%s:%s", d.UserID, d.DigestDate)
	_, err = jobs.Enqueue(ctx, r.pool, registry, jobs.EnqueueParams{
		Handler:  emailSendHandler,
		Priority: jobs.PriorityNormal,
		Payload: map[string]any{
			"type": "notification", "to": toEmail, "to_name": toName,
			"template_data": map[string]any{"subject": d.Subject, "body": emailBody, "headers": headers},
		},
		OrgID:          &orgID,
		IdempotencyKey: &idemKey,
	})
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return fmt.Errorf("digest: enqueue email: %w", err)
	}
	return nil
}

func (r *Repo) gatherPathDays(ctx context.Context, userID, orgID string, now time.Time) ([]PathDay, error) {
	plans, err := r.paths.TodayPlan(ctx, orgID, userID, now)
	if err != nil {
		return nil, fmt.Errorf("digest: gather path plans: %w", err)
	}
	if len(plans) == 0 {
		return nil, nil
	}
	tomorrow, err := r.paths.TodayPlan(ctx, orgID, userID, now.AddDate(0, 0, 1))
	if err != nil {
		return nil, fmt.Errorf("digest: gather path tomorrow: %w", err)
	}
	today := make(map[string]int, len(plans))
	for _, p := range plans {
		if !p.Paused {
			today[p.PathID] = p.Day
		}
	}
	next := make(map[string][]paths.PlanItem, len(tomorrow))
	for _, t := range tomorrow {
		if day, ok := today[t.PathID]; ok && !t.Paused && t.Day != day {
			next[t.PathID] = t.Today
		}
	}
	due, err := r.paths.DueRevisions(ctx, userID, nil, now)
	if err != nil {
		return nil, fmt.Errorf("digest: gather path revisions: %w", err)
	}
	out := make([]PathDay, 0, len(plans))
	for _, p := range plans {
		d := PathDay{Plan: p, Tomorrow: next[p.PathID]}
		for _, v := range due {
			if v.PathID == p.PathID {
				d.Due = append(d.Due, v)
			}
		}
		e, err := r.journal.FindPathDayEntry(ctx, userID, p.PathID, p.LocalDate)
		if err != nil && !errors.Is(err, entries.ErrNotFound) {
			return nil, fmt.Errorf("digest: gather path log: %w", err)
		}
		if err == nil {
			d.Log = e.Content
		}
		out = append(out, d)
	}
	return out, nil
}
