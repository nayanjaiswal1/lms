package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/usertz"
)

const (
	behaviorWindowDays = 28
	maxLearnerNotes    = 8
	maxLearnerNoteLen  = 160
	maxSessionMinutes  = 120
)

// Behavior is how the learner studies, measured from concept_attempts (no AI, no new
// writes): when, how often, how long, how accurately and where they slip. Every number
// is over the last 28 days so it keeps following them.
type Behavior struct {
	ActiveDays  int    `json:"active_days"`
	PeakHour    *int   `json:"peak_hour,omitempty"`
	AvgSessMin  int    `json:"avg_session_min,omitempty"`
	HitRate     *int   `json:"hit_rate,omitempty"`
	HitRate7d   *int   `json:"hit_rate_7d,omitempty"`
	TopErr      string `json:"top_err,omitempty"`
	TopErrShare int    `json:"top_err_pct,omitempty"`
}

// Learner is the compact profile handed to the AI at session start.
type Learner struct {
	Behavior Behavior `json:"behavior"`
	Notes    []string `json:"notes"`
}

func (l Learner) isEmpty() bool { return l.Behavior.ActiveDays == 0 && len(l.Notes) == 0 }

func pct(hit, total int) *int {
	if total == 0 {
		return nil
	}
	v := hit * 100 / total
	return &v
}

func (s *Service) Learner(ctx context.Context, userID string, now time.Time) (Learner, error) {
	b, err := s.behavior(ctx, userID, now)
	if err != nil {
		return Learner{}, err
	}
	notes, err := s.LearnerNotes(ctx, userID)
	if err != nil {
		return Learner{}, err
	}
	return Learner{Behavior: b, Notes: notes}, nil
}

func (s *Service) behavior(ctx context.Context, userID string, now time.Time) (Behavior, error) {
	loc, err := usertz.Location(ctx, s.pool, userID)
	if err != nil {
		return Behavior{}, err
	}
	since := now.AddDate(0, 0, -behaviorWindowDays)
	week := now.AddDate(0, 0, -7)
	var b Behavior
	var hits, misses, hits7, misses7 int
	err = s.pool.QueryRow(ctx, `
		SELECT count(DISTINCT (occurred_at AT TIME ZONE $2)::date),
		       count(*) FILTER (WHERE outcome = 'hit'),  count(*) FILTER (WHERE outcome = 'miss'),
		       count(*) FILTER (WHERE outcome = 'hit'  AND occurred_at >= $4),
		       count(*) FILTER (WHERE outcome = 'miss' AND occurred_at >= $4),
		       (SELECT extract(hour FROM occurred_at AT TIME ZONE $2)::int FROM concept_attempts
		         WHERE user_id = $1 AND voided_at IS NULL AND occurred_at >= $3
		         GROUP BY 1 ORDER BY count(*) DESC, 1 LIMIT 1)
		  FROM concept_attempts
		 WHERE user_id = $1 AND voided_at IS NULL AND occurred_at >= $3`,
		userID, loc.String(), since, week).Scan(&b.ActiveDays, &hits, &misses, &hits7, &misses7, &b.PeakHour)
	if err != nil {
		return Behavior{}, fmt.Errorf("behavior totals: %w", err)
	}
	if b.ActiveDays == 0 {
		return b, nil
	}
	b.HitRate, b.HitRate7d = pct(hits, hits+misses), pct(hits7, hits7+misses7)

	var avg *float64
	err = s.pool.QueryRow(ctx, `
		SELECT avg(m) FROM (
		  SELECT LEAST(extract(epoch FROM max(occurred_at) - min(occurred_at)) / 60, $3) AS m
		    FROM concept_attempts
		   WHERE user_id = $1 AND voided_at IS NULL AND conn_id IS NOT NULL AND occurred_at >= $2
		   GROUP BY conn_id HAVING count(*) > 1) x`, userID, since, maxSessionMinutes).Scan(&avg)
	if err != nil {
		return Behavior{}, fmt.Errorf("behavior session length: %w", err)
	}
	if avg != nil {
		b.AvgSessMin = int(*avg + 0.5)
	}

	err = s.pool.QueryRow(ctx, `
		SELECT err_type, (c * 100 / t)::int FROM (
		  SELECT err_type, count(*) c, sum(count(*)) OVER () t FROM concept_attempts
		   WHERE user_id = $1 AND outcome = 'miss' AND voided_at IS NULL AND err_type IS NOT NULL AND occurred_at >= $2
		   GROUP BY err_type) x ORDER BY c DESC, err_type LIMIT 1`, userID, since).Scan(&b.TopErr, &b.TopErrShare)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Behavior{}, fmt.Errorf("behavior top error: %w", err)
	}
	return b, nil
}

func (s *Service) LearnerNotes(ctx context.Context, userID string) ([]string, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT notes FROM user_learning_patterns WHERE user_id = $1`, userID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read learner notes: %w", err)
	}
	out := []string{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode learner notes: %w", err)
	}
	return out, nil
}

// SetLearnerNotes replaces the whole list: the AI sends the full, current picture so
// stale notes drop out instead of piling up.
func (s *Service) SetLearnerNotes(ctx context.Context, userID string, notes []string) ([]string, error) {
	clean := make([]string, 0, len(notes))
	for _, n := range notes {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if utf8.RuneCountInString(n) > maxLearnerNoteLen {
			return nil, fmt.Errorf("%w: a note is at most %d characters", ErrInvalid, maxLearnerNoteLen)
		}
		clean = append(clean, n)
	}
	if len(clean) > maxLearnerNotes {
		return nil, fmt.Errorf("%w: at most %d notes", ErrInvalid, maxLearnerNotes)
	}
	raw, _ := json.Marshal(clean)
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO user_learning_patterns (user_id, notes) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET notes = EXCLUDED.notes`, userID, raw); err != nil {
		return nil, fmt.Errorf("store learner notes: %w", err)
	}
	return clean, nil
}
