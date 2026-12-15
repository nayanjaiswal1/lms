package knowledge

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

func (s *Service) LinkPoint(ctx context.Context, tx pgx.Tx, userID, concept, subject, label string) (conceptKey, point string, err error) {
	concept = strings.TrimSpace(concept)
	label = TruncateRunes(strings.TrimSpace(label), MaxLabelRunes)
	if concept == "" || utf8.RuneCountInString(concept) > MaxConceptRunes {
		return "", "", fmt.Errorf("%w: concept must be 1-%d characters", ErrInvalid, MaxConceptRunes)
	}
	if err := checkTopicName(concept); err != nil {
		return "", "", err
	}
	snapped, err := s.repo.snapConcept(ctx, tx, userID, concept)
	if err != nil {
		return "", "", err
	}
	if snapped != "" {
		concept = snapped
	}
	cluster := TruncateRunes(strings.TrimSpace(subject), MaxConceptRunes)
	if cluster == "" {
		if cluster, err = s.repo.conceptSubject(ctx, tx, userID, concept); err != nil {
			return "", "", err
		}
	}
	if point, err = s.repo.snap(ctx, tx, userID, concept, label); err != nil {
		return "", "", err
	}
	if point == "" {
		if point = pointKey(label); point == "" {
			return "", "", fmt.Errorf("%w: point has no letters or digits", ErrInvalid)
		}
	}
	if err := lockPoint(ctx, tx, userID, concept, point); err != nil {
		return "", "", err
	}
	if err := s.repo.ensurePoint(ctx, tx, userID, concept, point, label, cluster); err != nil {
		return "", "", err
	}
	return concept, point, nil
}
