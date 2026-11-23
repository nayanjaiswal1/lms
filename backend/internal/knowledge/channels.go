package knowledge

import (
	"context"
	"fmt"
	"time"
)

// fixedWindow is how far back "fixed this week" looks.
const fixedWindow = 7 * 24 * time.Hour

// DueLabels is the point list a channel outside the AI client (revision mail,
// digest) may remind about: the same ranked, capped selection as the session plan.
func (s *Service) DueLabels(ctx context.Context, userID string) ([]string, error) {
	if on, err := s.Enabled(ctx, userID); err != nil || !on {
		return []string{}, err
	}
	prefs, err := s.repo.prefs(ctx, userID)
	if err != nil {
		return nil, err
	}
	pts, err := s.repo.dueCandidates(ctx, userID, "")
	if err != nil {
		return nil, err
	}
	reviewed, err := s.repo.reviewedToday(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	byRef := make(map[int]string, len(pts))
	cands := make([]Candidate, 0, len(pts))
	for _, p := range pts {
		byRef[p.Ref] = p.Label
		cands = append(cands, Candidate{Ref: p.Ref, Cluster: p.ClusterKey, Status: p.Status, Level: p.Level, IntervalDays: p.IntervalDays, DueAt: p.DueAt})
	}
	out := []string{}
	for _, c := range Select(cands, prefs, reviewed, now) {
		out = append(out, byRef[c.Ref])
	}
	return out, nil
}

// FixedLabels lists up to limit points the learner got wrong and then fixed in the
// last week, newest first. Read from the cache; no AI call.
func (s *Service) FixedLabels(ctx context.Context, userID string, limit int) ([]string, error) {
	if on, err := s.Enabled(ctx, userID); err != nil || !on {
		return []string{}, err
	}
	rows, err := s.repo.pool.Query(ctx,
		`SELECT label FROM user_concept_state
		  WHERE user_id = $1 AND status IN ('fixed', 'mastered') AND misses > 0 AND last_seen_at >= $2
		  ORDER BY last_seen_at DESC LIMIT $3`, userID, s.now().Add(-fixedWindow), limit)
	if err != nil {
		return nil, fmt.Errorf("fixed labels: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			return nil, fmt.Errorf("scan fixed label: %w", err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
