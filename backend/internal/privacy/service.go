package privacy

import (
	"context"

	"github.com/mindforge/backend/internal/session"
)

type Service struct {
	repo  *Repo
	cache *session.Cache
}

func NewService(repo *Repo, cache *session.Cache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) Export(ctx context.Context, userID string) (map[string]any, error) {
	return s.repo.ExportData(ctx, userID)
}

func (s *Service) DeleteAccount(ctx context.Context, userID string) error {
	if err := s.repo.AnonymizeAndDeletePII(ctx, userID); err != nil {
		return err
	}
	s.cache.InvalidateVersionCache(ctx, userID)
	return nil
}
