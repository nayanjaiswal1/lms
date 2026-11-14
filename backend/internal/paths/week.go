package paths

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/usertz"
)

// weekDays is the recap window: today and the six local days before it.
const weekDays = 7

// WeekNote is the user's own note on an item they finished during the week.
type WeekNote struct {
	Title string `json:"title"`
	Notes string `json:"notes"`
}

// WeekSummary is one tracked path's last-7-days recap. Missed days never reset anything: DaysActive is a plain
// count, PausedDays is the days of the window spent waiting on a day (logged pauses plus the current one), and
// MostSlipped is the oldest item left behind by a move-on.
type WeekSummary struct {
	PathTitle   string     `json:"path_title"`
	DaysActive  int        `json:"days_active"` // distinct local days in the window with at least one item done
	Notes       []WeekNote `json:"notes"`
	PausedDays  int        `json:"paused_days"`
	MostSlipped string     `json:"most_slipped,omitempty"`
}

// WeekSummaries recaps every path userID tracks with a start date over the 7 local days ending at now.
func (r *Repo) WeekSummaries(ctx context.Context, orgID, userID string, now time.Time) ([]WeekSummary, error) {
	loc, err := usertz.Location(ctx, r.pool, userID)
	if err != nil {
		return nil, fmt.Errorf("paths: week summary: %w", err)
	}
	plans, err := TodayAndOverdue(ctx, r.pool, orgID, userID, now)
	if err != nil {
		return nil, err
	}
	from := time.Date(now.In(loc).Year(), now.In(loc).Month(), now.In(loc).Day(), 0, 0, 0, 0, loc).AddDate(0, 0, 1-weekDays)
	today := dateOf(now.In(loc))
	out := []WeekSummary{}
	for _, p := range plans {
		s := WeekSummary{PathTitle: p.PathTitle, Notes: []WeekNote{}}
		if len(p.CarriedOver) > 0 {
			s.MostSlipped = p.CarriedOver[0].Title
		}
		rows, err := r.pool.Query(ctx,
			`SELECT upp.solved_at, si.title, COALESCE(upp.notes::text, '')
			   FROM user_problem_progress upp
			   JOIN path_items si ON si.topic_tag = upp.topic_tag AND si.path_id = $2
			   JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = upp.user_id
			  WHERE upp.user_id = $1 AND upp.status = 'done' AND upp.solved_at >= $3
			  ORDER BY upp.solved_at`, userID, p.PathID, from)
		if err != nil {
			return nil, fmt.Errorf("paths: week summary: %w", err)
		}
		days := map[string]bool{}
		for rows.Next() {
			var at time.Time
			var title, notes string
			if err := rows.Scan(&at, &title, &notes); err != nil {
				rows.Close()
				return nil, fmt.Errorf("paths: scan week summary: %w", err)
			}
			days[at.In(loc).Format(time.DateOnly)] = true
			if txt := tiptapText(notes); txt != "" {
				s.Notes = append(s.Notes, WeekNote{Title: title, Notes: txt})
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("paths: week summary rows: %w", err)
		}
		s.DaysActive = len(days)
		if err := r.pool.QueryRow(ctx,
			`SELECT COALESCE(SUM(GREATEST(0, LEAST(resumed_on, $4::date + 1) - GREATEST(paused_on, $3::date))), 0)::int
			   FROM path_pauses WHERE user_id = $1 AND path_id = $2`,
			userID, p.PathID, from.Format(time.DateOnly), today.Format(time.DateOnly)).Scan(&s.PausedDays); err != nil {
			return nil, fmt.Errorf("paths: week paused days: %w", err)
		}
		if p.Paused && p.PausedSince != nil {
			if since, err := time.Parse(time.DateOnly, *p.PausedSince); err == nil {
				if f := dateOf(from); since.Before(f) {
					since = f
				}
				s.PausedDays += int(today.Sub(since).Hours()/24) + 1
			}
		}
		out = append(out, s)
	}
	return out, nil
}
