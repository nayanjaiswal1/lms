package legal

import (
	"context"
	"errors"
	"fmt"
)

var ErrInvalid = errors.New("legal: invalid input")

type Service struct {
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Status(ctx context.Context, userID string) ([]string, error) {
	latest, err := s.repo.LatestVersions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("legal.Status: %w", err)
	}
	var needed []string
	for _, docType := range AllDocTypes {
		if latest[docType] != CurrentVersion(docType) {
			needed = append(needed, docType)
		}
	}
	return needed, nil
}

func (s *Service) Accept(ctx context.Context, userID, docType string, ip *string) (Acceptance, error) {
	if !IsValidDocType(docType) {
		return Acceptance{}, fmt.Errorf("%w: doc_type must be one of terms, privacy", ErrInvalid)
	}
	return s.repo.RecordAcceptance(ctx, userID, docType, CurrentVersion(docType), ip)
}
