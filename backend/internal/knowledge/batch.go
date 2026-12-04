package knowledge

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxBatchItems = 20

	MaxNewPointsPerDay = 5000

	MaxSigRunes = 120

	MaxBatchLabelRunes = 60
	maxBatchIdemRunes  = 100
)

type BatchItem struct {
	Concept string
	Label   string
	Outcome Outcome
	Score   *int
	Level   int
	ErrType string
	Sig     string
	Q       string
}

type BatchResult struct {
	R     int    `json:"r"`
	LNext int    `json:"l_next"`
	Due   string `json:"due,omitempty"`
	M     Status `json:"m"`
}

func itemQuality(it BatchItem) int {
	switch {
	case it.Score != nil:
		return QualityFromScore(min(max(*it.Score, 0), 100))
	case it.Outcome == OutcomeHit:
		return 2
	default:
		return 0
	}
}

func (s *Service) RecordBatch(ctx context.Context, userID, orgID, connID, idemKey string, items []BatchItem) (out []BatchResult, err error) {
	if len(items) == 0 || len(items) > MaxBatchItems {
		return nil, fmt.Errorf("%w: items must hold 1-%d entries", ErrInvalid, MaxBatchItems)
	}
	if idemKey == "" || utf8.RuneCountInString(idemKey) > maxBatchIdemRunes {
		return nil, fmt.Errorf("%w: idem_key must be 1-%d characters", ErrInvalid, maxBatchIdemRunes)
	}
	for _, it := range items {
		if utf8.RuneCountInString(strings.TrimSpace(it.Label)) > MaxBatchLabelRunes {
			return nil, fmt.Errorf("%w: label must be at most %d characters", ErrInvalid, MaxBatchLabelRunes)
		}
		if utf8.RuneCountInString(it.Sig) > MaxSigRunes {
			return nil, fmt.Errorf("%w: sig must be at most %d characters", ErrInvalid, MaxSigRunes)
		}
		if it.Outcome != OutcomeHit && it.Outcome != OutcomeMiss && it.Outcome != OutcomeTaught {
			return nil, fmt.Errorf("%w: outcome must be hit, miss or taught", ErrInvalid)
		}
	}
	created, err := s.repo.newPointsToday(ctx, userID)
	if err != nil {
		return nil, err
	}
	if created+len(items) > MaxNewPointsPerDay {
		return nil, fmt.Errorf("%w: daily limit of %d new points reached", ErrInvalid, MaxNewPointsPerDay)
	}
	defer func() {
		if err != nil {
			if _, uerr := s.UndoKey(ctx, userID, idemKey); uerr != nil {
				err = errors.Join(err, fmt.Errorf("reverting batch: %w", uerr))
			}
		}
	}()
	out = make([]BatchResult, 0, len(items))
	for i, it := range items {
		in := RecordInput{
			UserID: userID, OrgID: orgID, Concept: strings.TrimSpace(it.Concept), Point: it.Label,
			Outcome: it.Outcome, Level: it.Level, Quality: itemQuality(it), Source: SourceMCP, ConnID: connID,
			IdemKey: fmt.Sprintf("%s:%d", idemKey, i), ErrType: it.ErrType, ErrSig: it.Sig,
		}
		if strings.TrimSpace(it.Q) != "" {
			in.QFP = Fingerprint(it.Q)
		}
		res, err := s.Record(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		r := BatchResult{R: res.Point.Ref, LNext: min(res.Point.Level+1, LevelMax), M: res.Point.Status}
		if !res.Point.DueAt.IsZero() {
			r.Due = res.Point.DueAt.UTC().Format(dateLayout)
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *Service) UndoKey(ctx context.Context, userID, idemKey string) (int, error) {
	ids, err := s.repo.attemptIDsByKey(ctx, userID, idemKey)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		if _, err := s.Undo(ctx, userID, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				continue
			}
			return n, err
		}
		n++
	}
	return n, nil
}

func (r *Repo) newPointsToday(ctx context.Context, userID string) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM (
		   SELECT 1 FROM concept_attempts WHERE user_id = $1 GROUP BY concept_key, point_key
		   HAVING min(recorded_at) >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC') t`, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("new points today: %w", err)
	}
	return n, nil
}

func (r *Repo) attemptIDsByKey(ctx context.Context, userID, idemKey string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id FROM concept_attempts WHERE user_id = $1 AND voided_at IS NULL AND idem_key LIKE $2 || ':%'
		  ORDER BY recorded_at LIMIT $3`, userID, likeEscaper.Replace(idemKey), MaxBatchItems)
	if err != nil {
		return nil, fmt.Errorf("attempts by key: %w", err)
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan attempt id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
