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

// Export returns the caller's full exportable data bundle.
func (s *Service) Export(ctx context.Context, userID string) (map[string]any, error) {
	return s.repo.ExportData(ctx, userID)
}

// DeleteAccount anonymizes userID's personal data, deactivates the account and
// kills every session in one transaction, then drops the cached session
// version so live access tokens are refused immediately. The handler has
// already re-verified the caller (auth.StepUp).
func (s *Service) DeleteAccount(ctx context.Context, userID string) error {
	if err := s.repo.AnonymizeAndDeletePII(ctx, userID); err != nil {
		return err
	}
	s.cache.InvalidateVersionCache(ctx, userID)
	return nil
}
