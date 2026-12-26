package authz

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"

	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/session"
)

var ErrNotHeld = errors.New("forbidden: you cannot grant a permission you do not hold")

var ErrLastOwner = errors.New("forbidden: cannot revoke tenant_admin from the last owner")

var ErrOwnerOnly = errors.New("forbidden: only an organization owner can grant administrative permissions")

const tenantAdminRole = "tenant_admin"

func (s *AdminService) requireOwnerForAdminGrant(ctx context.Context, actorID, tenantID string, codes []string) error {
	ownerOnly, err := s.adminRepo.AnyOwnerOnly(ctx, codes)
	if err != nil {
		return err
	}
	if !ownerOnly {
		return nil
	}
	if role, ok := middleware.LiveOrgRole(ctx, s.adminRepo.pool, actorID, tenantID); !ok || role != middleware.RoleOwner {
		return ErrOwnerOnly
	}
	return nil
}

func (s *AdminService) requireNotOwnerRole(ctx context.Context, roleID string) error {
	role, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return err
	}
	if role != nil && role.IsSystem && role.Name == sysrole.OwnerRole {
		return fmt.Errorf("%w: %s follows the member's owner label", ErrOwnerOnly, sysrole.OwnerRole)
	}
	return nil
}

func (s *AdminService) requireOutranks(ctx context.Context, actorID, tenantID, targetUserID string) error {
	actorRole, ok := middleware.LiveOrgRole(ctx, s.adminRepo.pool, actorID, tenantID)
	if !ok {
		return fmt.Errorf("%w: actor is not an active member of this organization", ErrOutranked)
	}
	if actorID == targetUserID || actorRole == middleware.RoleOwner {
		return nil
	}
	targetRole, ok := middleware.LiveOrgRole(ctx, s.adminRepo.pool, targetUserID, tenantID)
	if !ok {
		return nil
	}
	if !outranks(actorRole, targetRole) {
		return ErrOutranked
	}
	return nil
}

func outranks(actorRole, targetRole string) bool {
	return actorRole == middleware.RoleOwner || middleware.OrgRoleRank[actorRole] > middleware.OrgRoleRank[targetRole]
}

func grantableOrgRoles(actorRole string) []string {
	var out []string
	for label := range middleware.OrgRoleRank {
		if outranks(actorRole, label) {
			out = append(out, label)
		}
	}
	slices.Sort(out)
	return out
}

func (s *AdminService) requireHolds(ctx context.Context, actorID, tenantID string, codes []string) error {
	held, err := s.svc.GetEffectivePermissions(ctx, actorID, tenantID)
	if err != nil {
		return fmt.Errorf("admin svc: load actor permissions: %w", err)
	}
	for _, c := range codes {
		if !slices.Contains(held, c) {
			return fmt.Errorf("%w: %s", ErrNotHeld, c)
		}
	}
	return nil
}

func permissionCodes(perms []Permission) []string {
	out := make([]string, len(perms))
	for i, p := range perms {
		out[i] = p.Code
	}
	return out
}

type AdminService struct {
	adminRepo *AdminRepo
	auditRepo *AuditRepo
	svc       *Service
	sessions  *session.Cache
}

func NewAdminService(adminRepo *AdminRepo, auditRepo *AuditRepo, svc *Service, sessions *session.Cache) *AdminService {
	return &AdminService{adminRepo: adminRepo, auditRepo: auditRepo, svc: svc, sessions: sessions}
}

func (s *AdminService) audit(ctx context.Context, orgID, actorID, action, entityType, entityID string, diff *AuditDiff) {
	err := s.auditRepo.Write(ctx, orgID, actorID, action, entityType, entityID, diff)
	if err != nil {
		err = s.auditRepo.Write(ctx, orgID, actorID, action, entityType, entityID, diff)
	}
	if err != nil {
		slog.ErrorContext(ctx, "authz: audit write failed", "action", action, "actor_id", actorID, "error", err)
	}
}

var (
	ErrRoleName      = errors.New("admin: invalid role name")
	ErrRoleNameTaken = errors.New("admin: role name taken")
	ErrRoleInUse     = errors.New("admin: role is still assigned")
)

var roleNameRe = regexp.MustCompile(`^[a-z0-9]+([-_][a-z0-9]+)*$`)

func validRoleName(name string) bool {
	return len(name) >= 2 && len(name) <= 80 && roleNameRe.MatchString(name)
}

func (s *AdminService) CreateRole(ctx context.Context, actorID, tenantID string, req CreateRoleRequest) (*Role, error) {
	if !validRoleName(req.Name) {
		return nil, ErrRoleName
	}

	role, err := s.adminRepo.CreateRole(ctx, tenantID, req.Name, req.Description)
	if err != nil {
		return nil, fmt.Errorf("admin svc: create role: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "role.create", "role", role.ID, &AuditDiff{After: role})
	return role, nil
}

func (s *AdminService) UpdateRole(ctx context.Context, actorID, tenantID, roleID string, req UpdateRoleRequest) (*Role, error) {
	before, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("admin svc: update role: %w", err)
	}
	if before == nil {
		return nil, fmt.Errorf("admin svc: update role: role not found")
	}
	if before.IsSystem {
		return nil, fmt.Errorf("admin svc: update role: cannot modify a system role")
	}
	if before.OrgID == nil || *before.OrgID != tenantID {
		return nil, fmt.Errorf("admin svc: update role: role does not belong to this org")
	}

	if req.Name != nil && *req.Name != before.Name && !validRoleName(*req.Name) {
		return nil, ErrRoleName
	}

	after, err := s.adminRepo.UpdateRole(ctx, roleID, req)
	if err != nil {
		return nil, fmt.Errorf("admin svc: update role: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "role.update", "role", roleID, &AuditDiff{Before: before, After: after})
	s.logCacheFlush(ctx, s.svc.InvalidateForRoleChange(ctx, roleID))
	return after, nil
}

func (s *AdminService) DeleteRole(ctx context.Context, actorID, tenantID, roleID string) error {
	before, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return fmt.Errorf("admin svc: delete role: %w", err)
	}
	if before == nil || before.OrgID == nil || *before.OrgID != tenantID {
		return fmt.Errorf("admin svc: delete role: role not found")
	}
	if err := s.adminRepo.DeleteRole(ctx, roleID, tenantID); err != nil {
		return fmt.Errorf("admin svc: delete role: %w", err)
	}
	s.audit(ctx, tenantID, actorID, "role.delete", "role", roleID, &AuditDiff{Before: before})
	return nil
}

func (s *AdminService) DisableRole(ctx context.Context, actorID, tenantID, roleID string) error {
	before, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return fmt.Errorf("admin svc: disable role: %w", err)
	}
	if before == nil {
		return fmt.Errorf("admin svc: disable role: role not found")
	}
	if before.IsSystem {
		return fmt.Errorf("admin svc: disable role: cannot disable a system role")
	}
	if before.OrgID == nil || *before.OrgID != tenantID {
		return fmt.Errorf("admin svc: disable role: role does not belong to this org")
	}

	if err := s.adminRepo.DisableRole(ctx, roleID, tenantID); err != nil {
		return fmt.Errorf("admin svc: disable role: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "role.disable", "role", roleID, &AuditDiff{Before: before})
	s.logCacheFlush(ctx, s.svc.InvalidateForRoleChange(ctx, roleID))
	return nil
}

func (s *AdminService) EnableRole(ctx context.Context, actorID, tenantID, roleID string) error {
	before, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return fmt.Errorf("admin svc: enable role: %w", err)
	}
	if before == nil {
		return fmt.Errorf("admin svc: enable role: role not found")
	}
	if before.IsSystem {
		return fmt.Errorf("admin svc: enable role: cannot enable a system role")
	}
	if before.OrgID == nil || *before.OrgID != tenantID {
		return fmt.Errorf("admin svc: enable role: role does not belong to this org")
	}

	if err := s.adminRepo.EnableRole(ctx, roleID, tenantID); err != nil {
		return fmt.Errorf("admin svc: enable role: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "role.enable", "role", roleID, &AuditDiff{Before: before})
	s.logCacheFlush(ctx, s.svc.InvalidateForRoleChange(ctx, roleID))
	return nil
}

func (s *AdminService) SetRolePermissions(ctx context.Context, actorID, tenantID, roleID string, req SetPermissionsRequest) ([]Permission, error) {
	role, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: %w", err)
	}
	if role == nil {
		return nil, fmt.Errorf("admin svc: set role permissions: role not found")
	}
	if role.IsSystem {
		return nil, fmt.Errorf("admin svc: set role permissions: cannot modify a system role")
	}
	if role.OrgID == nil || *role.OrgID != tenantID {
		return nil, fmt.Errorf("admin svc: set role permissions: role does not belong to this org")
	}

	requested, err := s.adminRepo.GetPermissionsByIDs(ctx, req.PermissionIDs)
	if err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: resolve permissions: %w", err)
	}
	if err := s.requireHolds(ctx, actorID, tenantID, permissionCodes(requested)); err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: %w", err)
	}
	if err := s.requireOwnerForAdminGrant(ctx, actorID, tenantID, permissionCodes(requested)); err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: %w", err)
	}

	before, err := s.adminRepo.GetRolePermissions(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: get before: %w", err)
	}

	if err := s.adminRepo.SetRolePermissions(ctx, roleID, tenantID, req.PermissionIDs); err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: %w", err)
	}

	after, err := s.adminRepo.GetRolePermissions(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("admin svc: set role permissions: get after: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "role.permissions.set", "role", roleID,
		&AuditDiff{Before: before, After: after})
	s.logCacheFlush(ctx, s.svc.InvalidateForRoleChange(ctx, roleID))
	return after, nil
}

func (s *AdminService) AssignRole(ctx context.Context, actorID, tenantID, targetUserID, roleID string) error {
	if err := s.requireOutranks(ctx, actorID, tenantID, targetUserID); err != nil {
		return fmt.Errorf("admin svc: assign role: %w", err)
	}
	if err := s.requireNotOwnerRole(ctx, roleID); err != nil {
		return fmt.Errorf("admin svc: assign role: %w", err)
	}
	granted, err := s.adminRepo.GetRolePermissions(ctx, roleID)
	if err != nil {
		return fmt.Errorf("admin svc: assign role: %w", err)
	}
	if err := s.requireHolds(ctx, actorID, tenantID, permissionCodes(granted)); err != nil {
		return fmt.Errorf("admin svc: assign role: %w", err)
	}
	if err := s.requireOwnerForAdminGrant(ctx, actorID, tenantID, permissionCodes(granted)); err != nil {
		return fmt.Errorf("admin svc: assign role: %w", err)
	}
	if err := s.adminRepo.AssignRole(ctx, targetUserID, roleID, tenantID); err != nil {
		return fmt.Errorf("admin svc: assign role: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "user.role.assign", "user_role",
		targetUserID+"/"+roleID, &AuditDiff{After: map[string]string{
			"user_id": targetUserID,
			"role_id": roleID,
			"org_id":  tenantID,
		}})
	s.logCacheFlush(ctx, s.svc.InvalidateUser(ctx, targetUserID, tenantID))
	return nil
}

func (s *AdminService) RevokeRole(ctx context.Context, actorID, tenantID, targetUserID, roleID string) error {
	if err := s.requireOutranks(ctx, actorID, tenantID, targetUserID); err != nil {
		return fmt.Errorf("admin svc: revoke role: %w", err)
	}
	if err := s.requireNotOwnerRole(ctx, roleID); err != nil {
		return fmt.Errorf("admin svc: revoke role: %w", err)
	}
	if err := s.requireNotLastOwnerAdmin(ctx, tenantID, targetUserID, roleID); err != nil {
		return fmt.Errorf("admin svc: revoke role: %w", err)
	}
	if err := s.adminRepo.RevokeRole(ctx, targetUserID, roleID, tenantID); err != nil {
		return fmt.Errorf("admin svc: revoke role: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "user.role.revoke", "user_role",
		targetUserID+"/"+roleID, &AuditDiff{Before: map[string]string{
			"user_id": targetUserID,
			"role_id": roleID,
			"org_id":  tenantID,
		}})
	s.logCacheFlush(ctx, s.svc.InvalidateUser(ctx, targetUserID, tenantID))
	return nil
}

func (s *AdminService) GrantUserPermission(ctx context.Context, actorID, tenantID, targetUserID, permissionID string) error {
	if err := s.requireOutranks(ctx, actorID, tenantID, targetUserID); err != nil {
		return fmt.Errorf("admin svc: grant user permission: %w", err)
	}
	perms, err := s.adminRepo.GetPermissionsByIDs(ctx, []string{permissionID})
	if err != nil {
		return fmt.Errorf("admin svc: grant user permission: %w", err)
	}
	if len(perms) == 0 {
		return fmt.Errorf("admin svc: grant user permission: permission not found")
	}
	if err := s.requireHolds(ctx, actorID, tenantID, permissionCodes(perms)); err != nil {
		return fmt.Errorf("admin svc: grant user permission: %w", err)
	}
	if err := s.requireOwnerForAdminGrant(ctx, actorID, tenantID, permissionCodes(perms)); err != nil {
		return fmt.Errorf("admin svc: grant user permission: %w", err)
	}
	if err := s.adminRepo.GrantUserPermission(ctx, targetUserID, tenantID, permissionID, actorID); err != nil {
		return fmt.Errorf("admin svc: grant user permission: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "user.permission.grant", "user_permission",
		targetUserID+"/"+permissionID, &AuditDiff{After: map[string]string{
			"user_id":       targetUserID,
			"permission_id": permissionID,
			"org_id":        tenantID,
		}})
	s.logCacheFlush(ctx, s.svc.InvalidateUser(ctx, targetUserID, tenantID))
	return nil
}

func (s *AdminService) RevokeUserPermission(ctx context.Context, actorID, tenantID, targetUserID, permissionID string) error {
	if err := s.requireOutranks(ctx, actorID, tenantID, targetUserID); err != nil {
		return fmt.Errorf("admin svc: revoke user permission: %w", err)
	}
	if err := s.adminRepo.RevokeUserPermission(ctx, targetUserID, tenantID, permissionID); err != nil {
		return fmt.Errorf("admin svc: revoke user permission: %w", err)
	}

	s.audit(ctx, tenantID, actorID, "user.permission.revoke", "user_permission",
		targetUserID+"/"+permissionID, &AuditDiff{Before: map[string]string{
			"user_id":       targetUserID,
			"permission_id": permissionID,
			"org_id":        tenantID,
		}})
	s.logCacheFlush(ctx, s.svc.InvalidateUser(ctx, targetUserID, tenantID))
	return nil
}

func ValidUserStatus(s string) bool {
	return s == "active" || s == "suspended" || s == "deactivated"
}

func (s *AdminService) SetUserStatus(ctx context.Context, actorID, tenantID, targetUserID, status, reason string) error {
	if !ValidUserStatus(status) {
		return fmt.Errorf("admin svc: set user status: invalid status %q", status)
	}
	if actorID == targetUserID {
		return fmt.Errorf("forbidden: you cannot change your own account status")
	}

	superAdmin, err := s.adminRepo.IsSuperAdmin(ctx, actorID)
	if err != nil {
		return fmt.Errorf("admin svc: set user status: %w", err)
	}
	var previous string
	applied := status
	if superAdmin {
		previous, err = s.adminRepo.SetUserStatus(ctx, targetUserID, tenantID, status, reason)
	} else {
		applied = "active"
		if status != "active" {
			applied = "suspended"
		}
		previous, err = s.adminRepo.SetMemberStatus(ctx, actorID, targetUserID, tenantID, applied)
	}
	if err != nil {
		return fmt.Errorf("admin svc: set user status: %w", err)
	}
	if previous == applied {
		return nil
	}

	s.audit(ctx, tenantID, actorID, "user.status.set", "user",
		targetUserID, &AuditDiff{
			Before: map[string]string{"status": previous},
			After:  map[string]string{"status": applied, "reason": reason},
		})

	if s.sessions != nil {
		s.sessions.InvalidateVersionCache(ctx, targetUserID)
	}
	s.logCacheFlush(ctx, s.svc.InvalidateUser(ctx, targetUserID, tenantID))
	return nil
}

func (s *AdminService) logCacheFlush(ctx context.Context, err error) {
	if err != nil {
		slog.ErrorContext(ctx, "authz: permission cache flush failed", "error", err)
	}
}

func (s *AdminService) requireNotLastOwnerAdmin(ctx context.Context, tenantID, targetUserID, roleID string) error {
	role, err := s.adminRepo.GetRole(ctx, roleID)
	if err != nil {
		return err
	}
	if role == nil || !role.IsSystem || role.Name != tenantAdminRole {
		return nil
	}
	targetRole, ok := middleware.LiveOrgRole(ctx, s.adminRepo.pool, targetUserID, tenantID)
	if !ok || targetRole != middleware.RoleOwner {
		return nil
	}
	others, err := s.adminRepo.CountOtherOwnersWithRole(ctx, tenantID, roleID, targetUserID)
	if err != nil {
		return err
	}
	if others == 0 {
		return ErrLastOwner
	}
	return nil
}
