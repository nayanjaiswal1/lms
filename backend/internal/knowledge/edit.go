package knowledge

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/metrics"
)

const MaxEdits = 100

type EditOp string

const (
	EditReset    EditOp = "reset"
	EditKnown    EditOp = "known"
	EditSuppress EditOp = "suppress"
	EditRelabel  EditOp = "relabel"
	EditMerge    EditOp = "merge"
)

type Edit struct {
	Concept string `json:"concept"`
	Point   string `json:"point"`
	Op      EditOp `json:"op"`
	Label   string `json:"label,omitempty"`
	Into    string `json:"into,omitempty"`
}

var editOutcome = map[EditOp]Outcome{EditReset: OutcomeReset, EditKnown: OutcomeKnown, EditSuppress: OutcomeSuppress}

func (e Edit) validate() error {
	if strings.TrimSpace(e.Concept) == "" || utf8.RuneCountInString(e.Concept) > MaxConceptRunes || e.Point == "" {
		return fmt.Errorf("%w: concept and point required", ErrInvalid)
	}
	switch e.Op {
	case EditReset, EditKnown, EditSuppress:
	case EditRelabel:
		if l := strings.TrimSpace(e.Label); l == "" || utf8.RuneCountInString(l) > MaxLabelRunes {
			return fmt.Errorf("%w: label must be 1-%d characters", ErrInvalid, MaxLabelRunes)
		}
	case EditMerge:
		if e.Into == "" || e.Into == e.Point {
			return fmt.Errorf("%w: merge needs a different target point", ErrInvalid)
		}
	default:
		return fmt.Errorf("%w: unknown op %q", ErrInvalid, e.Op)
	}
	return nil
}

func (s *Service) Edit(ctx context.Context, userID string, edits []Edit) ([]PointState, error) {
	if userID == "" || len(edits) == 0 || len(edits) > MaxEdits {
		return nil, fmt.Errorf("%w: 1-%d edits required", ErrInvalid, MaxEdits)
	}
	type key struct{ concept, point string }
	var keys []key
	for _, e := range edits {
		if err := e.validate(); err != nil {
			return nil, err
		}
		keys = append(keys, key{e.Concept, e.Point})
		if e.Op == EditMerge {
			keys = append(keys, key{e.Concept, e.Into})
		}
	}
	slices.SortFunc(keys, func(a, b key) int {
		return strings.Compare(a.concept+"\x00"+a.point, b.concept+"\x00"+b.point)
	})
	keys = slices.Compact(keys)

	var out []PointState
	var recorded int
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		recorded = 0
		for _, k := range keys {
			if err := lockPoint(ctx, tx, userID, k.concept, k.point); err != nil {
				return err
			}
		}
		gone := map[key]bool{}
		touched := []key{}
		for _, e := range edits {
			k := key{e.Concept, e.Point}
			ok, err := s.repo.pointExists(ctx, tx, userID, e.Concept, e.Point)
			if err != nil {
				return err
			}
			if !ok {
				return ErrNotFound
			}
			switch e.Op {
			case EditRelabel:
				var twin string
				if twin, err = s.repo.twin(ctx, tx, userID, e.Concept, e.Label, e.Point); err == nil && twin != "" {
					if err = s.mergeInto(ctx, tx, userID, placed{concept: e.Concept, point: e.Point}, e.Concept, twin); err == nil {
						gone[k] = true
						k = key{e.Concept, twin}
					}
				}
				if err == nil {
					_, err = tx.Exec(ctx, `UPDATE user_concept_state SET label = $4, updated_at = now()
					  WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`,
						userID, k.concept, k.point, strings.TrimSpace(e.Label))
				}
			case EditMerge:
				if _, err = s.mergeTx(ctx, tx, userID, e.Concept, e.Point, e.Into); err == nil {
					gone[k] = true
					k = key{e.Concept, e.Into}
				}
			default:
				if _, err = s.repo.insertAttempt(ctx, tx, newAttempt{
					UserID: userID, Concept: e.Concept, Point: e.Point, Outcome: editOutcome[e.Op],
					Source: SourceManual, OccurredAt: s.now(),
				}); err == nil {
					recorded++
					err = s.recompute(ctx, tx, userID, e.Concept, e.Point)
				}
			}
			if err != nil {
				return err
			}
			touched = append(touched, k)
		}
		seen := map[key]bool{}
		for _, k := range touched {
			if gone[k] || seen[k] {
				continue
			}
			seen[k] = true
			p, err := s.repo.getPoint(ctx, tx, userID, k.concept, k.point)
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("knowledge edit: %w", err)
	}
	for range recorded {
		metrics.KnowledgeRecorded(SourceManual)
	}
	if out == nil {
		out = []PointState{}
	}
	return out, nil
}
