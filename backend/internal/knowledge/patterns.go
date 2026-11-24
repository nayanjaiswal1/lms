package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// patternWindowDays is how far back misses count towards recurring errors and repeat misses.
	patternWindowDays = 28
	// idleDays is the silence after which a subject is idle; idleMaxDays stops ancient subjects listing forever.
	idleDays    = 7
	idleMaxDays = 90
	// repeatSessions is the number of distinct sessions (conn_id) a concept must be missed in.
	repeatSessions = 3
	// patternCap bounds every list of the stored snapshot; contextPatternCap bounds what get_learning_context returns.
	patternCap        = 10
	contextPatternCap = 3
	minRecurring      = 2
)

// RecurringError is the most repeated error signature of one concept.
type RecurringError struct {
	Concept string `json:"c"`
	Sig     string `json:"sig"`
	N       int    `json:"n"`
}

// RepeatMiss is a concept missed in several distinct sessions.
type RepeatMiss struct {
	Concept  string `json:"c"`
	Sessions int    `json:"sessions"`
}

// IdleSubject is a subject (cluster) with no activity for over a week.
type IdleSubject struct {
	Subject  string `json:"k"`
	LastSeen string `json:"last_seen"`
	Days     int    `json:"days"`
}

// Patterns is the weekly snapshot: what keeps going wrong and what went quiet.
type Patterns struct {
	RecurringErrors []RecurringError `json:"recurring_errors"`
	RepeatMisses    []RepeatMiss     `json:"repeat_misses"`
	IdleSubjects    []IdleSubject    `json:"idle_subjects"`
	ComputedAt      *time.Time       `json:"computed_at,omitempty"`
}

func emptyPatterns() Patterns {
	return Patterns{RecurringErrors: []RecurringError{}, RepeatMisses: []RepeatMiss{}, IdleSubjects: []IdleSubject{}}
}

// IsEmpty reports whether the snapshot holds nothing.
func (p Patterns) IsEmpty() bool {
	return len(p.RecurringErrors) == 0 && len(p.RepeatMisses) == 0 && len(p.IdleSubjects) == 0
}

// capped returns a copy with every list cut to n.
func (p Patterns) capped(n int) Patterns {
	p.RecurringErrors = p.RecurringErrors[:min(n, len(p.RecurringErrors))]
	p.RepeatMisses = p.RepeatMisses[:min(n, len(p.RepeatMisses))]
	p.IdleSubjects = p.IdleSubjects[:min(n, len(p.IdleSubjects))]
	p.ComputedAt = nil
	return p
}

// Patterns reads the learner's snapshot; empty lists when none was computed yet.
func (s *Service) Patterns(ctx context.Context, userID string) (Patterns, error) {
	var raw []byte
	var at time.Time
	err := s.pool.QueryRow(ctx, `SELECT patterns, computed_at FROM user_learning_patterns WHERE user_id = $1`, userID).Scan(&raw, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return emptyPatterns(), nil
	}
	if err != nil {
		return Patterns{}, fmt.Errorf("read patterns: %w", err)
	}
	p := emptyPatterns()
	if err := json.Unmarshal(raw, &p); err != nil {
		return Patterns{}, fmt.Errorf("decode patterns: %w", err)
	}
	p.ComputedAt = &at
	return p, nil
}

// RefreshPatterns recomputes one learner's snapshot as of now and stores it. A
// rerun with the same data writes the same snapshot.
func (s *Service) RefreshPatterns(ctx context.Context, userID string, now time.Time) error {
	p := emptyPatterns()
	since := now.AddDate(0, 0, -patternWindowDays)

	rows, err := s.pool.Query(ctx, `
		SELECT concept_key, err_sig, n FROM (
		  SELECT concept_key, err_sig, count(*)::int AS n,
		         row_number() OVER (PARTITION BY concept_key ORDER BY count(*) DESC, max(occurred_at) DESC, err_sig) AS rn
		    FROM concept_attempts
		   WHERE user_id = $1 AND outcome = 'miss' AND voided_at IS NULL
		     AND err_sig IS NOT NULL AND err_sig <> '' AND occurred_at >= $2
		   GROUP BY concept_key, err_sig) t
		 WHERE rn = 1 AND n >= $3 ORDER BY n DESC, concept_key LIMIT $4`, userID, since, minRecurring, patternCap)
	if err != nil {
		return fmt.Errorf("recurring errors: %w", err)
	}
	if p.RecurringErrors, err = pgx.CollectRows(rows, pgx.RowToStructByPos[RecurringError]); err != nil {
		return fmt.Errorf("recurring errors: %w", err)
	}

	rows, err = s.pool.Query(ctx, `
		SELECT concept_key, count(DISTINCT conn_id)::int AS sessions FROM concept_attempts
		 WHERE user_id = $1 AND outcome = 'miss' AND voided_at IS NULL
		   AND conn_id IS NOT NULL AND occurred_at >= $2
		 GROUP BY concept_key HAVING count(DISTINCT conn_id) >= $3
		 ORDER BY sessions DESC, concept_key LIMIT $4`, userID, since, repeatSessions, patternCap)
	if err != nil {
		return fmt.Errorf("repeat misses: %w", err)
	}
	if p.RepeatMisses, err = pgx.CollectRows(rows, pgx.RowToStructByPos[RepeatMiss]); err != nil {
		return fmt.Errorf("repeat misses: %w", err)
	}

	rows, err = s.pool.Query(ctx, `
		SELECT cluster_key, max(last_seen_at) FROM user_concept_state
		 WHERE user_id = $1 AND status <> 'suppressed'
		 GROUP BY cluster_key
		HAVING max(last_seen_at) < $2 AND max(last_seen_at) >= $3
		 ORDER BY max(last_seen_at) DESC, cluster_key LIMIT $4`,
		userID, now.AddDate(0, 0, -idleDays), now.AddDate(0, 0, -idleMaxDays), patternCap)
	if err != nil {
		return fmt.Errorf("idle subjects: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var seen time.Time
		if err := rows.Scan(&k, &seen); err != nil {
			return fmt.Errorf("scan idle subject: %w", err)
		}
		p.IdleSubjects = append(p.IdleSubjects, IdleSubject{Subject: k, LastSeen: seen.UTC().Format(dateLayout), Days: int(now.Sub(seen).Hours() / 24)})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("idle subjects: %w", err)
	}

	raw, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("encode patterns: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO user_learning_patterns (user_id, patterns, computed_at) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET patterns = EXCLUDED.patterns, computed_at = EXCLUDED.computed_at`,
		userID, raw, now); err != nil {
		return fmt.Errorf("store patterns: %w", err)
	}
	return nil
}

// PatternUsers lists who needs a refresh: learners with a miss in the pattern
// window or an existing snapshot (so a stale one is cleared).
func (s *Service) PatternUsers(ctx context.Context, now time.Time) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT user_id::text FROM concept_attempts WHERE occurred_at >= $1 AND outcome = 'miss'
		UNION SELECT user_id::text FROM user_learning_patterns
		UNION SELECT user_id::text FROM user_concept_state WHERE last_seen_at >= $2`,
		now.AddDate(0, 0, -patternWindowDays), now.AddDate(0, 0, -idleMaxDays))
	if err != nil {
		return nil, fmt.Errorf("pattern users: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("pattern users: %w", err)
	}
	return out, nil
}
