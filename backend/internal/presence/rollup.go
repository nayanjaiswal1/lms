package presence

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

// Rollup is the hourly job: for every registered kind and public subject it records unique visitors per UTC
// day and calendar month, rebuilds the stats snapshot, and drops guest rows idle past LearnerRetention. One
// subject failing does not stop the others; the first error is returned after all ran.
func (s *Service) Rollup(ctx context.Context, now time.Time) error {
	now = now.UTC()
	var first error
	for name, k := range s.kinds {
		ids, err := k.PublicSubjectIDs(ctx)
		if err != nil {
			first = firstErr(first, fmt.Errorf("presence: list %s subjects: %w", name, err))
			continue
		}
		for _, id := range ids {
			if err := s.rollupSubject(ctx, name, k, id, now); err != nil {
				slog.ErrorContext(ctx, "presence: rollup failed", "kind", name, "subject", id, "error", err)
				first = firstErr(first, err)
			}
		}
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM presence_learners WHERE updated_at < $1`, now.Add(-LearnerRetention)); err != nil {
		first = firstErr(first, fmt.Errorf("presence: purge learners: %w", err))
	}
	return first
}

func firstErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// monthUnion counts distinct visitors over every day of the month of `month` up to `today`: PFCOUNT over
// several keys is a true union, so a visitor on 20 days counts once (summing the days would count them 20 times).
func (s *Service) monthUnion(ctx context.Context, kind, subjectID string, month, today time.Time) (int, error) {
	var keys []string
	for d := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC); d.Month() == month.Month() && !d.After(today); d = d.AddDate(0, 0, 1) {
		keys = append(keys, hllKey(kind, subjectID, d))
	}
	n, err := s.rdb.PFCount(ctx, keys...).Result()
	if err != nil {
		return 0, fmt.Errorf("presence: pfcount month: %w", err)
	}
	return int(n), nil
}

func (s *Service) rollupSubject(ctx context.Context, kind string, k Kind, id string, now time.Time) error {
	today := startOfDay(now)
	yesterday := today.AddDate(0, 0, -1)

	// Yesterday is recounted so pings that landed after midnight are included. The previous month is recounted
	// too while it is still within the HyperLogLog TTL, so its last run before it expires is its final value.
	type row struct {
		period string
		start  time.Time
		n      int
	}
	var rows []row
	for _, d := range []time.Time{yesterday, today} {
		n, err := s.rdb.PFCount(ctx, hllKey(kind, id, d)).Result()
		if err != nil {
			return fmt.Errorf("presence: pfcount day: %w", err)
		}
		rows = append(rows, row{"day", d, int(n)})
	}
	monthNow := 0
	for _, m := range []time.Time{yesterday, today} {
		n, err := s.monthUnion(ctx, kind, id, m, today)
		if err != nil {
			return err
		}
		if m.Equal(today) {
			monthNow = n
		}
		rows = append(rows, row{"month", time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, time.UTC), n})
	}

	prog, err := k.UserProgress(ctx, id)
	if err != nil {
		return fmt.Errorf("presence: user progress: %w", err)
	}
	var buckets [bucketCount]int
	var percents []int
	active := 0
	cutoff := now.Add(-activeWindow)
	for _, u := range prog.Learner {
		if b := BucketOf(u.Done, prog.Total); b > 0 {
			buckets[b-1]++
			percents = append(percents, min(u.Done*100/prog.Total, 100))
			if u.Last.After(cutoff) {
				active++
			}
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("presence: rollup begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for _, r := range rows {
		if _, err := tx.Exec(ctx,
			`INSERT INTO presence_visitor_history (kind, subject_id, period, period_start, visitors) VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (kind, subject_id, period, period_start) DO UPDATE SET visitors = EXCLUDED.visitors`,
			kind, id, r.period, r.start, r.n); err != nil {
			return fmt.Errorf("presence: upsert history: %w", err)
		}
	}

	// A guest row without a percent (sent by an older client) counts at its bucket's midpoint.
	grows, err := tx.Query(ctx,
		`SELECT bucket, percent, updated_at > $3
		   FROM presence_learners WHERE kind = $1 AND subject_id = $2`, kind, id, cutoff)
	if err != nil {
		return fmt.Errorf("presence: guest buckets: %w", err)
	}
	for grows.Next() {
		var b int
		var pct *int
		var recent bool
		if err := grows.Scan(&b, &pct, &recent); err != nil {
			grows.Close()
			return fmt.Errorf("presence: scan guest buckets: %w", err)
		}
		buckets[b-1]++
		if pct != nil {
			percents = append(percents, *pct)
		} else {
			percents = append(percents, bucketMid[b-1])
		}
		if recent {
			active++
		}
	}
	grows.Close()
	if err := grows.Err(); err != nil {
		return fmt.Errorf("presence: guest buckets: %w", err)
	}

	learners := 0
	for _, n := range buckets {
		learners += n
	}
	if learners < MinLearners {
		if _, err := tx.Exec(ctx, `DELETE FROM presence_stats WHERE kind = $1 AND subject_id = $2`, kind, id); err != nil {
			return fmt.Errorf("presence: hide stats: %w", err)
		}
		return commit(ctx, tx)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO presence_stats (kind, subject_id, visitors_month, learners, active_7d, median_progress, buckets, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, now())
		 ON CONFLICT (kind, subject_id) DO UPDATE SET visitors_month = EXCLUDED.visitors_month, learners = EXCLUDED.learners,
		   active_7d = EXCLUDED.active_7d, median_progress = EXCLUDED.median_progress, buckets = EXCLUDED.buckets, updated_at = now()`,
		kind, id, monthNow, learners, active, median(percents), buckets[:]); err != nil {
		return fmt.Errorf("presence: upsert stats: %w", err)
	}
	return commit(ctx, tx)
}

type committer interface{ Commit(context.Context) error }

func commit(ctx context.Context, tx committer) error {
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("presence: rollup commit: %w", err)
	}
	return nil
}

// median returns the middle learner's progress percent (the lower middle for an even count); 0 for none.
func median(percents []int) int {
	if len(percents) == 0 {
		return 0
	}
	slices.Sort(percents)
	return percents[(len(percents)-1)/2]
}
