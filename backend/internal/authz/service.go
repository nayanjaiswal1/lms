package authz

import (
	"context"
	"fmt"
	"log/slog"
)

type Service struct {
	repo  *Repo
	cache *Cache
}

func NewService(repo *Repo, cache *Cache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) GetEffectivePermissions(ctx context.Context, userID, tenantID string) ([]string, error) {
	cached, err := s.cache.Get(ctx, tenantID, userID)
	if err != nil {
		slog.Warn("authz service: cache get failed, falling back to db",
			"user_id", userID, "org_id", tenantID, "error", err)
	}
	if cached != nil {
		return cached, nil
	}

	codes, err := s.repo.GetEffectivePermissions(ctx, userID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("authz service: get effective permissions: %w", err)
	}

	if setErr := s.cache.Set(ctx, tenantID, userID, codes); setErr != nil {
		slog.Warn("authz service: cache set failed",
			"user_id", userID, "org_id", tenantID, "error", setErr)
	}

	return codes, nil
}

func (s *Service) HasPermission(ctx context.Context, userID, tenantID, code string) (bool, error) {
	codes, err := s.GetEffectivePermissions(ctx, userID, tenantID)
	if err != nil {
		return false, fmt.Errorf("authz service: has permission: %w", err)
	}
	for _, c := range codes {
		if c == code {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) HasAnyPermission(ctx context.Context, userID, tenantID string, codes ...string) (bool, error) {
	effective, err := s.GetEffectivePermissions(ctx, userID, tenantID)
	if err != nil {
		return false, fmt.Errorf("authz service: has any permission: %w", err)
	}
	held := make(map[string]struct{}, len(effective))
	for _, c := range effective {
		held[c] = struct{}{}
	}
	for _, code := range codes {
		if _, ok := held[code]; ok {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) HasAllPermissions(ctx context.Context, userID, tenantID string, codes ...string) (bool, error) {
	effective, err := s.GetEffectivePermissions(ctx, userID, tenantID)
	if err != nil {
		return false, fmt.Errorf("authz service: has all permissions: %w", err)
	}
	held := make(map[string]struct{}, len(effective))
	for _, c := range effective {
		held[c] = struct{}{}
	}
	for _, code := range codes {
		if _, ok := held[code]; !ok {
			return false, nil
		}
	}
	return true, nil
}

func (s *Service) OrgPermissionHolders(ctx context.Context, orgID, code string) ([]string, error) {
	userIDs, err := s.repo.OrgPermissionHolders(ctx, orgID, code)
	if err != nil {
		return nil, fmt.Errorf("authz service: org permission holders: %w", err)
	}
	return userIDs, nil
}

func (s *Service) InvalidateUser(ctx context.Context, userID, tenantID string) error {
	if err := s.cache.Invalidate(ctx, tenantID, userID); err != nil {
		return fmt.Errorf("authz service: invalidate user: %w", err)
	}
	return nil
}

func (s *Service) InvalidateForRoleChange(ctx context.Context, roleID string) error {
	assignments, err := s.repo.GetAssignmentsForRole(ctx, roleID)
	if err != nil {
		return fmt.Errorf("authz service: invalidate for role change: %w", err)
	}

	var lastErr error
	for _, a := range assignments {
		if err := s.cache.Invalidate(ctx, a.OrgID, a.UserID); err != nil {
			slog.Warn("authz service: invalidate for role change: partial failure",
				"role_id", roleID, "user_id", a.UserID, "org_id", a.OrgID, "error", err)
			lastErr = err
		}
	}
	if lastErr != nil {
		return fmt.Errorf("authz service: invalidate for role change: %w", lastErr)
	}
	return nil
}

func (s *Service) MyRoles(ctx context.Context, userID, orgID string) ([]MyRole, error) {
	return s.repo.MyRoles(ctx, userID, orgID)
}

func (s *Service) SetActiveRole(ctx context.Context, userID, orgID string, roleID *string) error {
	if err := s.repo.SetActiveRole(ctx, userID, orgID, roleID); err != nil {
		return err
	}
	if err := s.cache.Invalidate(ctx, orgID, userID); err != nil {
		return fmt.Errorf("authz service: set active role: %w", err)
	}
	return nil
}
