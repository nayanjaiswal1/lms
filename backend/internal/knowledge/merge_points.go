package knowledge

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

func (s *Service) PrepareUndo(ctx context.Context, tx pgx.Tx, userID, label string, concepts []string) error {
	concepts = slices.Compact(slices.Sorted(slices.Values(concepts)))
	for _, c := range concepts {
		if err := lockConcept(ctx, tx, userID, c); err != nil {
			return err
		}
	}
	return s.saveUndo(ctx, tx, userID, label, concepts)
}

func (s *Service) MergePointsIn(ctx context.Context, tx pgx.Tx, userID, fromConcept, fromPoint, intoConcept, intoPoint string) error {
	if err := s.repo.mergePoints(ctx, tx, userID, fromConcept, fromPoint, intoConcept, intoPoint); err != nil {
		return err
	}
	if err := s.recompute(ctx, tx, userID, intoConcept, intoPoint); err != nil {
		return fmt.Errorf("merge points: %w", err)
	}
	return nil
}
