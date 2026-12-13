package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	patternWindowDays = 28

	idleDays    = 7
	idleMaxDays = 90

	repeatSessions = 3

	patternCap        = 10
	contextPatternCap = 3
	minRecurring      = 2
)

type RecurringError struct {
	Concept string `json:"c"`
	Sig     string `json:"sig"`
	N       int    `json:"n"`
}

type RepeatMiss struct {
	Concept  string `json:"c"`
	Sessions int    `json:"sessions"`
}

type IdleSubject struct {
	Subject  string `json:"k"`
	LastSeen string `json:"last_seen"`
	Days     int    `json:"days"`
}

type Patterns struct {
	RecurringErrors []RecurringError `json:"recurring_errors"`
	RepeatMisses    []RepeatMiss     `json:"repeat_misses"`
	IdleSubjects    []IdleSubject    `json:"idle_subjects"`
	ComputedAt      *time.Time       `json:"computed_at,omitempty"`
}

func emptyPatterns() Patterns {
	return Patterns{RecurringErrors: []RecurringError{}, RepeatMisses: []RepeatMiss{}, IdleSubjects: []IdleSubject{}}
}

func (p Patterns) IsEmpty() bool {
	return len(p.RecurringErrors) == 0 && len(p.RepeatMisses) == 0 && len(p.IdleSubjects) == 0
}

func (p Patterns) capped(n int) Patterns {
	p.RecurringErrors = p.RecurringErrors[:min(n, len(p.RecurringErrors))]
	p.RepeatMisses = p.RepeatMisses[:min(n, len(p.RepeatMisses))]
	p.IdleSubjects = p.IdleSubjects[:min(n, len(p.IdleSubjects))]
	p.ComputedAt = nil
	return p
}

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
	p.RecurringErrors = slices.DeleteFunc(p.RecurringErrors, func(r RecurringError) bool { return CleanSig(r.Sig) == "" })
	p.ComputedAt = &at
	return p, nil
}

func (s *Service) RefreshPatterns(ctx context.Context, userID string, now time.Time) error {
	p := emptyPatterns()
	since := now.AddDate(0, 0, -patternWindowDays)

	rows, err := s.pool.Query(ctx, `
		SELECT concept_key, err_sig, count(*)::int AS n
		  FROM concept_attempts
		 WHERE user_id = $1 AND outcome = 'miss' AND voided_at IS NULL
		   AND err_sig IS NOT NULL AND err_sig <> '' AND occurred_at >= $2
		 GROUP BY concept_key, err_sig HAVING count(*) >= $3
		 ORDER BY concept_key, count(*) DESC, max(occurred_at) DESC, err_sig`, userID, since, minRecurring)
	if err != nil {
		return fmt.Errorf("recurring errors: %w", err)
	}
	sigs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[RecurringError])
	if err != nil {
		return fmt.Errorf("recurring errors: %w", err)
	}
	p.RecurringErrors = topRecurring(sigs)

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

func topRecurring(rows []RecurringError) []RecurringError {
	out := []RecurringError{}
	for _, r := range rows {
		if len(out) > 0 && out[len(out)-1].Concept == r.Concept {
			continue
		}
		if r.Sig = CleanSig(r.Sig); r.Sig != "" {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b RecurringError) int {
		if a.N != b.N {
			return b.N - a.N
		}
		return strings.Compare(a.Concept, b.Concept)
	})
	return out[:min(len(out), patternCap)]
}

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
