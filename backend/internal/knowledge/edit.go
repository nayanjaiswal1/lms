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

// MaxEdits bounds one batch edit.
const MaxEdits = 100

// EditOp is what a learner can do to one point from the knowledge page.
type EditOp string

const (
	EditReset    EditOp = "reset"    // forget the history, start again
	EditKnown    EditOp = "known"    // "I already know this"
	EditSuppress EditOp = "suppress" // never ask about this again
	EditRelabel  EditOp = "relabel"  // rename the point
	EditMerge    EditOp = "merge"    // fold this point into Into
)

// Edit is one change to one of the user's points.
type Edit struct {
	Concept string `json:"concept"`
	Point   string `json:"point"`
	Op      EditOp `json:"op"`
	Label   string `json:"label,omitempty"` // relabel
	Into    string `json:"into,omitempty"`  // merge: point key that survives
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

// Edit applies every edit in one transaction: all of them or none. Points are
// locked up front in a fixed order so two concurrent batches cannot deadlock.
// It returns the final state of each surviving point the batch touched.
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
				_, err = tx.Exec(ctx, `UPDATE user_concept_state SET label = $4, updated_at = now()
				  WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`,
					userID, e.Concept, e.Point, strings.TrimSpace(e.Label))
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
