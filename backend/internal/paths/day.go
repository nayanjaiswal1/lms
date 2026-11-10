package paths

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/usertz"
)

// The single place that decides which day of a path a user is on. A day only arrives once the one before it is
// done: the stored cursor (user_paths.current_day_offset, started on current_day_since) moves forward as items
// are finished, and a day left open simply keeps waiting (a "pause") instead of piling work onto later days.
// Reads run advance in memory and never write; the writes that can change the answer (progress, reset, start
// date, move on) save the result in their own transaction through syncDayTx.

// How a pause ended (path_pauses.how).
const (
	pauseCompleted = "completed"
	pauseMovedOn   = "moved_on"
	pauseRestarted = "restarted"
)

// dayQuerier is the surface the day writes need; pgx.Tx satisfies it.
type dayQuerier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// trackedPath is one user_paths row with a start date, as stored.
type trackedPath struct {
	PathID, Slug, Name string
	StartedOn, Since   time.Time // dates at UTC midnight; Since is when day Cur began
	Cur                int       // 0-based day_offset the user is on
}

// dayStat is one day_offset of a path for one user.
type dayStat struct {
	Open     int        // items not done or revisit
	LastDone *time.Time // local date of the latest solved_at among finished items
}

// dayStats are a path's scheduled days; a day_offset with no entry holds no items (a rest day).
type dayStats struct {
	Last int // highest day_offset, -1 when nothing is scheduled
	By   map[int]dayStat
}

// pauseRow is one finished (or abandoned) wait on a day, ready to insert into path_pauses.
type pauseRow struct {
	DayOffset           int
	PausedOn, ResumedOn time.Time
	ItemsOpen           int
	How                 string
}

// DayState is the evaluated position of one path for one user on one local date.
type DayState struct {
	Cur         int
	Since       time.Time
	Finished    bool      // Cur is past the last scheduled day
	Paused      bool      // Cur's day should have been left by now but still has open items
	PausedSince time.Time // first day of the wait; only meaningful when Paused
	DaysBehind  int       // calendar days elapsed since started_on beyond the day reached
	OpenOnCur   int
	Pauses      []pauseRow // waits that ended on the way to Cur, for the writers to log
}

// pathDay is a tracked path with its evaluated state.
type pathDay struct {
	trackedPath
	State DayState
}

func addDay(t time.Time, n int) time.Time { return t.AddDate(0, 0, n) }

// dateOf cuts t to its calendar date in t's own location, as a UTC-midnight value comparable with DB dates.
func dateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// advance moves the cursor (cur, started on since) forward as far as today allows. While day cur is done, the
// next day starts on the later of the day after since and the day after the latest item was finished; it
// arrives only once that date is today or past. A day finished after its successor was due is logged as a
// completed pause from since+1 up to (excluding) the day after it was finished, which is when the next day starts.
func advance(cur int, since, today time.Time, days dayStats) (int, time.Time, []pauseRow) {
	var pauses []pauseRow
	for cur <= days.Last {
		st := days.By[cur]
		if st.Open > 0 {
			break
		}
		start := addDay(since, 1)
		if st.LastDone != nil {
			done := *st.LastDone
			if done.After(today) {
				done = today
			}
			next := addDay(done, 1)
			if next.After(start) {
				pauses = append(pauses, pauseRow{DayOffset: cur, PausedOn: start, ResumedOn: next, How: pauseCompleted})
				start = next
			}
		}
		if start.After(today) {
			break
		}
		cur, since = cur+1, start
	}
	return cur, since, pauses
}

// stateOf evaluates a tracked path on the local date today.
func stateOf(t trackedPath, today time.Time, days dayStats) DayState {
	cur, since, pauses := advance(t.Cur, t.Since, today, days)
	s := DayState{Cur: cur, Since: since, Finished: cur > days.Last, Pauses: pauses}
	if !s.Finished {
		s.OpenOnCur = days.By[cur].Open
		if next := addDay(since, 1); s.OpenOnCur > 0 && !next.After(today) {
			s.Paused, s.PausedSince = true, next
		}
	}
	s.DaysBehind = max(0, int(today.Sub(t.StartedOn).Hours()/24)-cur)
	return s
}

// dueOn is the date item offset falls on for this state, nil for a day already left behind. A paused path's
// current day is today and the days after it follow from there.
func (s DayState) dueOn(today time.Time, offset int) *string {
	if offset < s.Cur {
		return nil
	}
	base := s.Since
	if s.Paused {
		base = today
	}
	d := addDay(base, offset-s.Cur).Format(time.DateOnly)
	return &d
}

// loadTracked reads userID's dated paths (system paths or paths of orgID; empty orgID means any org), narrowed
// to pathIDs when given, ordered by name. lock takes the rows FOR UPDATE for the writers.
func loadTracked(ctx context.Context, q Querier, orgID, userID string, pathIDs []string, lock bool) ([]trackedPath, error) {
	sql := `SELECT p.id::text, p.slug, p.name, up.started_on, COALESCE(up.current_day_since, up.started_on), up.current_day_offset
	          FROM user_paths up
	          JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL
	         WHERE up.user_id = $1 AND up.started_on IS NOT NULL
	           AND ($2::uuid IS NULL OR p.org_id IS NULL OR p.org_id = $2::uuid)
	           AND (cardinality($3::uuid[]) = 0 OR p.id = ANY($3::uuid[]))
	         ORDER BY p.name, p.id`
	if lock {
		sql += ` FOR UPDATE OF up`
	}
	if pathIDs == nil {
		pathIDs = []string{}
	}
	rows, err := q.Query(ctx, sql, userID, nullable(orgID), pathIDs)
	if err != nil {
		return nil, fmt.Errorf("paths: load tracked: %w", err)
	}
	defer rows.Close()
	var out []trackedPath
	for rows.Next() {
		var t trackedPath
		if err := rows.Scan(&t.PathID, &t.Slug, &t.Name, &t.StartedOn, &t.Since, &t.Cur); err != nil {
			return nil, fmt.Errorf("paths: scan tracked: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: load tracked rows: %w", err)
	}
	return out, nil
}

// loadDayStats reads, per scheduled day of each path, how many items userID still has open and when the
// latest one was finished (as a date in loc).
func loadDayStats(ctx context.Context, q Querier, userID string, pathIDs []string, loc *time.Location) (map[string]dayStats, error) {
	rows, err := q.Query(ctx,
		`SELECT si.path_id::text, si.day_offset,
		        COUNT(*) FILTER (WHERE COALESCE(upp.status, 'todo') NOT IN ('done', 'revisit')),
		        MAX(upp.solved_at) FILTER (WHERE upp.status IN ('done', 'revisit'))
		   FROM path_items si
		   LEFT JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $1
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $1 AND NOT `+hiddenOnSheetSQL+`
		  WHERE si.path_id = ANY($2::uuid[]) AND si.day_offset IS NOT NULL
		  GROUP BY si.path_id, si.day_offset`, userID, pathIDs)
	if err != nil {
		return nil, fmt.Errorf("paths: load day stats: %w", err)
	}
	defer rows.Close()
	out := map[string]dayStats{}
	for rows.Next() {
		var id string
		var off, open int
		var last *time.Time
		if err := rows.Scan(&id, &off, &open, &last); err != nil {
			return nil, fmt.Errorf("paths: scan day stats: %w", err)
		}
		ds, ok := out[id]
		if !ok {
			ds = dayStats{Last: -1, By: map[int]dayStat{}}
		}
		st := dayStat{Open: open}
		if last != nil {
			d := dateOf(last.In(loc))
			st.LastDone = &d
		}
		ds.By[off] = st
		ds.Last = max(ds.Last, off)
		out[id] = ds
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: load day stats rows: %w", err)
	}
	return out, nil
}

// loadDays evaluates every dated path of userID (or just pathIDs) at now, which must be in the user's own
// timezone. lock is for writers inside a transaction.
func loadDays(ctx context.Context, q Querier, orgID, userID string, pathIDs []string, now time.Time, lock bool) ([]pathDay, error) {
	tracked, err := loadTracked(ctx, q, orgID, userID, pathIDs, lock)
	if err != nil || len(tracked) == 0 {
		return nil, err
	}
	ids := make([]string, len(tracked))
	for i, t := range tracked {
		ids[i] = t.PathID
	}
	stats, err := loadDayStats(ctx, q, userID, ids, now.Location())
	if err != nil {
		return nil, err
	}
	today := dateOf(now)
	out := make([]pathDay, len(tracked))
	for i, t := range tracked {
		ds, ok := stats[t.PathID]
		if !ok {
			ds = dayStats{Last: -1}
		}
		out[i] = pathDay{trackedPath: t, State: stateOf(t, today, ds)}
	}
	return out, nil
}

// userNow is the current time in userID's timezone.
func userNow(ctx context.Context, q usertz.Querier, userID string) (time.Time, error) {
	loc, err := usertz.Location(ctx, q, userID)
	if err != nil {
		return time.Time{}, fmt.Errorf("paths: user time: %w", err)
	}
	return time.Now().In(loc), nil
}

// savePauses logs finished pauses; re-running with the same rows adds nothing.
func savePauses(ctx context.Context, tx dayQuerier, userID, pathID string, rows []pauseRow) error {
	for _, p := range rows {
		if _, err := tx.Exec(ctx,
			`INSERT INTO path_pauses (user_id, path_id, day_offset, paused_on, resumed_on, items_open, how)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (user_id, path_id, day_offset, paused_on) DO NOTHING`,
			userID, pathID, p.DayOffset, p.PausedOn, p.ResumedOn, p.ItemsOpen, p.How); err != nil {
			return fmt.Errorf("paths: log pause: %w", err)
		}
	}
	return nil
}

// saveCursor stores where day cur began.
func saveCursor(ctx context.Context, tx dayQuerier, userID, pathID string, cur int, since time.Time) error {
	if _, err := tx.Exec(ctx,
		`UPDATE user_paths SET current_day_offset = $3, current_day_since = $4 WHERE user_id = $1 AND path_id = $2`,
		userID, pathID, cur, since); err != nil {
		return fmt.Errorf("paths: save day: %w", err)
	}
	return nil
}

// abandonedPause is the pause a user leaves on purpose (move on, restart) while paused, or none.
func (d pathDay) abandonedPause(today time.Time, how string) []pauseRow {
	// ponytail: the table requires resumed_on > paused_on, so leaving on the very day the pause began is not
	// logged; it lasted no full day.
	if !d.State.Paused || !today.After(d.State.PausedSince) {
		return nil
	}
	return []pauseRow{{DayOffset: d.State.Cur, PausedOn: d.State.PausedSince, ResumedOn: today, ItemsOpen: d.State.OpenOnCur, How: how}}
}

// syncDayTx brings the stored day of the given paths up to date inside the transaction that changed progress,
// logging the waits that ended on the way. Safe to repeat.
func syncDayTx(ctx context.Context, tx dayQuerier, userID string, pathIDs []string) error {
	if len(pathIDs) == 0 {
		return nil
	}
	now, err := userNow(ctx, tx, userID)
	if err != nil {
		return err
	}
	days, err := loadDays(ctx, tx, "", userID, pathIDs, now, true)
	if err != nil {
		return err
	}
	for _, d := range days {
		if err := savePauses(ctx, tx, userID, d.PathID, d.State.Pauses); err != nil {
			return err
		}
		if d.State.Cur != d.Cur || !d.State.Since.Equal(d.Since) {
			if err := saveCursor(ctx, tx, userID, d.PathID, d.State.Cur, d.State.Since); err != nil {
				return err
			}
		}
	}
	return nil
}

// syncDayTags syncs every dated path of userID that holds one of topicTags.
func syncDayTags(ctx context.Context, tx dayQuerier, userID string, topicTags []string) error {
	if len(topicTags) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx,
		`SELECT DISTINCT up.path_id::text
		   FROM user_paths up JOIN path_items si ON si.path_id = up.path_id
		  WHERE up.user_id = $1 AND up.started_on IS NOT NULL AND si.day_offset IS NOT NULL AND si.topic_tag = ANY($2)`,
		userID, topicTags)
	if err != nil {
		return fmt.Errorf("paths: day paths of tags: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("paths: collect day paths: %w", err)
	}
	return syncDayTx(ctx, tx, userID, ids)
}

// moveOnTx leaves the paused day for the next one starting today; the open items stay visible as carried over.
// ErrNotPaused when the path is not waiting on a day.
func moveOnTx(ctx context.Context, tx dayQuerier, userID, pathID string, now time.Time) error {
	days, err := loadDays(ctx, tx, "", userID, []string{pathID}, now, true)
	if err != nil {
		return err
	}
	if len(days) == 0 {
		return ErrNotFound
	}
	d := days[0]
	if !d.State.Paused {
		return ErrNotPaused
	}
	today := dateOf(now)
	if err := savePauses(ctx, tx, userID, pathID, append(d.State.Pauses, d.abandonedPause(today, pauseMovedOn)...)); err != nil {
		return err
	}
	return saveCursor(ctx, tx, userID, pathID, d.State.Cur+1, today)
}

// restartTx puts the path back on its first day, logging the wait it abandons. startedOn ("YYYY-MM-DD") also
// moves the start date and day one begins then; empty keeps the start date and day one begins today (or the
// start date when that is still ahead). ErrNotFound when userID does not track the path.
func restartTx(ctx context.Context, tx dayQuerier, userID, pathID string, now time.Time, startedOn string) error {
	days, err := loadDays(ctx, tx, "", userID, []string{pathID}, now, true)
	if err != nil {
		return err
	}
	if len(days) > 0 {
		if err := savePauses(ctx, tx, userID, pathID, days[0].abandonedPause(dateOf(now), pauseRestarted)); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx,
		`UPDATE user_paths
		    SET started_on = COALESCE($3::date, started_on),
		        current_day_offset = 0,
		        current_day_since = COALESCE($3::date, GREATEST(started_on, $4::date))
		  WHERE user_id = $1 AND path_id = $2`,
		userID, pathID, nullable(startedOn), dateOf(now))
	if err != nil {
		return fmt.Errorf("paths: restart day: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AdvancePath moves userID off the day their path is paused on and returns the refreshed plan.
func (r *Repo) AdvancePath(ctx context.Context, orgID, userID, pathID string) (DayPlan, error) {
	now, err := userNow(ctx, r.pool, userID)
	if err != nil {
		return DayPlan{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return DayPlan{}, fmt.Errorf("paths: move on: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := moveOnTx(ctx, tx, userID, pathID, now); err != nil {
		return DayPlan{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return DayPlan{}, fmt.Errorf("paths: move on: commit: %w", err)
	}
	plans, err := dayPlansIn(ctx, r.pool, orgID, userID, pathID, now)
	if err != nil {
		return DayPlan{}, err
	}
	if len(plans) == 0 {
		return DayPlan{PathID: pathID, LocalDate: now.Format(time.DateOnly), Today: []PlanItem{}, CarriedOver: []PlanItem{}}, nil
	}
	return plans[0], nil
}

// PauseSummary is the history of waits a user has had on a path.
type PauseSummary struct {
	Count     int `json:"count"`
	TotalDays int `json:"total_days"`
}

// fillDay sets the caller's start date, day position and pause history on s; untracked leaves them unset.
func (r *Repo) fillDay(ctx context.Context, s *Path, userID string) error {
	s.StartedOn = nil
	now, err := userNow(ctx, r.pool, userID)
	if err != nil {
		return err
	}
	days, err := loadDays(ctx, r.pool, "", userID, []string{s.ID}, now, false)
	if err != nil || len(days) == 0 {
		return err
	}
	d := days[0]
	started := d.StartedOn.Format(time.DateOnly)
	cur := d.State.Cur + 1
	s.StartedOn, s.CurrentDay, s.DaysBehind = &started, &cur, d.State.DaysBehind
	if d.State.Paused {
		since := d.State.PausedSince.Format(time.DateOnly)
		s.PausedSince = &since
	}
	var sum PauseSummary
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*), COALESCE(SUM(resumed_on - paused_on), 0) FROM path_pauses WHERE user_id = $1 AND path_id = $2`,
		userID, s.ID).Scan(&sum.Count, &sum.TotalDays); err != nil {
		return fmt.Errorf("paths: pause summary: %w", err)
	}
	s.PauseSummary = &sum
	return nil
}
