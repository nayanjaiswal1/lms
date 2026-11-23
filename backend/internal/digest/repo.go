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

// emailSendHandler is jobs/handlers' HandlerEmailSend ("email.send"),
// duplicated here as a plain string literal for the same import-cycle
// reason as internal/notifications' own emailSendHandler const
// (internal/notifications/service.go): jobs/handlers imports domain
// packages — including, transitively, this one, since
// handlers/digest_user.go calls into it — so this package must never import
// jobs/handlers back. MUST stay in sync with handlers.HandlerEmailSend.
const emailSendHandler = "email.send"

// nextTasksLimit caps the path items fetched for the recap: enough for one
// next to-do per path plus due revisions, well above the 5 shown.
const nextTasksLimit = 10

// Repo is the data-access layer for the revision digest domain, composing
// the per-domain repos rather than duplicating their queries.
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

// AnchorDate returns userID's first-ever digest_date, or the zero Time if
// they have none yet — see DueCadences for how that zero value is
// interpreted (first digest is always daily-only).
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

// AlreadySent reports whether userID already has a revision_digests row for
// digestDate — the daily-cap check the nightly fan-out handler makes before
// even bothering to gather sources or spend an AI call.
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

// MonthlyCostUSD sums cost_usd for the current calendar month — for userID
// when non-nil (the per-user budget check), across every user when nil (the
// global budget check).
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

// HasActivity reports whether userID has any activity entry in [from, to) —
// the nightly handler's cheap existence check for gating the "daily"
// cadence (see MergeCadences), without pulling the full entry list
// GatherSources fetches once, later, inside digest.user.
func (r *Repo) HasActivity(ctx context.Context, userID, orgID string, from, to time.Time) (bool, error) {
	entries, err := r.activity.ListWindow(ctx, userID, orgID, from, to, 1)
	if err != nil {
		return false, fmt.Errorf("digest: has activity: %w", err)
	}
	return len(entries) > 0, nil
}

// GatherSources pulls everything one digest needs: activity in the window
// covering every cadence being merged tonight (local midnight based, see
// WindowFor), the student's next path-tracker tasks, their due SRS
// flashcards, tomorrow's calendar/planned tasks, today's habit completions
// and their streak. Only the activity is window-bound — the rest is always
// "what's next"/"what's due"/"how am I doing now", not historical.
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

// tomorrowPlan fetches what is scheduled for the user's next local day, plus
// their habits with today's completions — shared by GatherSources and
// HasPlanTomorrow so both read the same data the same way.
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

	// completions.occurred_on is a DATE, so the range is the local
	// calendar dates today..tomorrow expressed as UTC midnights.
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

// occurrencesIn keeps the events starting in [from, to), expanding recurring
// ones into their concrete occurrence in that range (ListRange returns the
// recurring base row with its original start).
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

// dateOnly is t's calendar date as a UTC midnight, the form DATE columns take.
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// recallRepeatDays is how long a card quoted in the recall section stays out
// of it, so the email does not ask the same question day after day.
const recallRepeatDays = 14

// recentRecallIDs are the cards quoted in the user's last recallRepeatDays digests.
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

// pickRecallCard chooses the card to quote from the already-fetched due
// cards, skipping those in recent: the newest ai_daily card created since
// todayStart, else the first remaining due card; nil when none qualify (the
// section is then omitted rather than repeating a question).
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

// HasPlanTomorrow reports whether anything is planned for the user's next
// local day — a calendar event, scheduled task, habit due, or a path task —
// the nightly handler's cheap gate for sending on a day with no activity.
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

// HasDueCards reports whether userID has any SRS flashcard or knowledge point due today or
// earlier — the nightly handler's cheap gating check, mirroring HasActivity,
// for the same reason: folding the former standalone "Cards due for review"
// email (handlers/srs.go) into this one means due cards must also be able to
// trigger tonight's send on their own, not just ride along when activity or
// a periodic cadence already earned one.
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

// InsertDigest persists d and enqueues its delivery email. jobs.Enqueue only
// ever accepts a *pgxpool.Pool, never a caller's tx (see jobs/store.go's
// Enqueue) — internal/notifications' own enqueueEmail documents exactly why
// a queued job row is always its own independent write, and this mirrors
// that precedent rather than fighting it. The 1-email/day cap is actually
// enforced by revision_digests' UNIQUE(user_id, digest_date) constraint, not
// by application logic: ON CONFLICT DO NOTHING here makes a racing retry
// (two digest.user jobs for the same user+night) a safe no-op instead of a
// constraint-violation error bubbling up as a job failure.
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
			return nil // another run already sent today's digest for this user
		}
		return fmt.Errorf("digest: insert digest: %w", err)
	}

	// The stored body stays link-free; only the emailed copy carries the
	// unsubscribe footer and headers.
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

// gatherPathDays builds one PathDay per followed path that has items today or carried over, reusing the shared
// paths.TodayAndOverdue so the digest, reminders and MCP agree on what is due.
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
		// A paused path has no tomorrow of its own: its pending day would only repeat the block above.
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
