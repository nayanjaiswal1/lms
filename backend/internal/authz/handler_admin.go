package authz

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/middleware"
)

// ─── Permissions ──────────────────────────────────────────────────────────────

// HandleListPermissions returns a paginated list of all platform permissions.
//
// GET /api/admin/rbac/permissions?module=courses&active=true&limit=20&offset=0
func (h *Handler) HandleListPermissions(w http.ResponseWriter, r *http.Request) {
	params := ListPermissionsParams{
		Module: h.queryString(r, "module"),
		Active: h.queryBoolPtr(r, "active"),
		Limit:  h.queryInt(r, "limit", 50),
		Offset: h.queryInt(r, "offset", 0),
	}

	perms, total, err := h.adminRepo.ListPermissions(r.Context(), params)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list permissions.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"permissions": perms,
		"total":       total,
	})
}

// ─── Roles ────────────────────────────────────────────────────────────────────

// roleChoice is what a view_members-only caller gets for a role: enough for
// the Users page role filter, without descriptions or editability flags.
type roleChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// HandleListRoles returns roles visible to the caller's tenant (own roles +
// all system roles). Callers holding only admin.view_members get role ids and
// names; the full role records need manage_roles or manage_permissions.
//
// GET /api/admin/rbac/roles?search=admin&active=true&limit=20&offset=0
func (h *Handler) HandleListRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	params := ListRolesParams{
		OrgID:         claims.OrgID,
		IncludeSystem: true,
		Search:        h.queryString(r, "search"),
		ActiveOnly:    h.queryString(r, "active") == "true",
		Limit:         h.queryInt(r, "limit", 20),
		Offset:        h.queryInt(r, "offset", 0),
	}

	roles, total, err := h.adminRepo.ListRoles(r.Context(), params)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list roles.")
		return
	}

	full, err := h.svc.HasAnyPermission(r.Context(), claims.UserID, claims.OrgID,
		"admin.manage_roles", "admin.manage_permissions")
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify permissions.")
		return
	}
	if !full {
		choices := make([]roleChoice, 0, len(roles))
		for _, role := range roles {
			choices = append(choices, roleChoice{ID: role.ID, Name: role.Name})
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"roles": choices, "total": total})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"roles": roles,
		"total": total,
	})
}

// HandleCreateRole creates a new tenant-owned role.
//
// POST /api/admin/rbac/roles
func (h *Handler) HandleCreateRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	var req CreateRoleRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	role, err := h.adminSvc.CreateRole(r.Context(), claims.UserID, claims.OrgID, req)
	if err != nil {
		if isValidationError(err) {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to create role.")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"role": role})
}

// HandleGetRole returns a single role by ID, provided it is accessible to the
// caller's tenant (system role or owned by the tenant).
//
// GET /api/admin/rbac/roles/{roleID}
func (h *Handler) HandleGetRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	roleID := chi.URLParam(r, "roleID")
	role, err := h.adminRepo.GetRole(r.Context(), roleID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch role.")
		return
	}
	if role == nil || !roleAccessible(role, claims.OrgID) {
		// Identical 404 regardless of whether the role exists — prevents probing.
		httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"role": role})
}

// HandleUpdateRole updates the name/description of a tenant-owned role.
//
// PUT /api/admin/rbac/roles/{roleID}
func (h *Handler) HandleUpdateRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	roleID := chi.URLParam(r, "roleID")
	var req UpdateRoleRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	role, err := h.adminSvc.UpdateRole(r.Context(), claims.UserID, claims.OrgID, roleID, req)
	if err != nil {
		switch {
		case isNotFound(err):
			httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		case isForbidden(err):
			httputil.WriteError(w, http.StatusForbidden, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to update role.")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"role": role})
}

// HandleDisableRole soft-deletes a role by setting is_active=false.
//
// DELETE /api/admin/rbac/roles/{roleID}
func (h *Handler) HandleDisableRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	roleID := chi.URLParam(r, "roleID")
	if err := h.adminSvc.DisableRole(r.Context(), claims.UserID, claims.OrgID, roleID); err != nil {
		switch {
		case isNotFound(err):
			httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		case isForbidden(err):
			httputil.WriteError(w, http.StatusForbidden, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to disable role.")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleEnableRole re-activates a previously disabled role.
//
// POST /api/admin/rbac/roles/{roleID}/enable
func (h *Handler) HandleEnableRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	roleID := chi.URLParam(r, "roleID")
	if err := h.adminSvc.EnableRole(r.Context(), claims.UserID, claims.OrgID, roleID); err != nil {
		switch {
		case isNotFound(err):
			httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		case isForbidden(err):
			httputil.WriteError(w, http.StatusForbidden, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to enable role.")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"message": "Role enabled."})
}

// HandleGetRolePermissions lists the permissions attached to a role.
//
// GET /api/admin/rbac/roles/{roleID}/permissions
func (h *Handler) HandleGetRolePermissions(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	roleID := chi.URLParam(r, "roleID")

	// Verify accessibility before returning permission data.
	role, err := h.adminRepo.GetRole(r.Context(), roleID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch role.")
		return
	}
	if role == nil || !roleAccessible(role, claims.OrgID) {
		httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		return
	}

	perms, err := h.adminRepo.GetRolePermissions(r.Context(), roleID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch role permissions.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"permissions": perms})
}

// HandleSetRolePermissions replaces the full permission set for a role.
//
// PUT /api/admin/rbac/roles/{roleID}/permissions
func (h *Handler) HandleSetRolePermissions(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	roleID := chi.URLParam(r, "roleID")
	var req SetPermissionsRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	perms, err := h.adminSvc.SetRolePermissions(r.Context(), claims.UserID, claims.OrgID, roleID, req)
	if err != nil {
		switch {
		case isNotFound(err):
			httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		case isForbidden(err):
			httputil.WriteError(w, http.StatusForbidden, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to set role permissions.")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"permissions": perms})
}

// ─── Users ────────────────────────────────────────────────────────────────────

// HandleListUsers returns the caller's tenant members, each annotated with
// their assigned RBAC role count.
//
// GET /api/admin/rbac/users?search=jane&limit=20&offset=0
func (h *Handler) HandleListUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	params := ListUsersParams{
		OrgID:  claims.OrgID,
		Search: h.queryString(r, "search"),
		Limit:  h.queryInt(r, "limit", 20),
		Offset: h.queryInt(r, "offset", 0),
	}

	users, total, err := h.adminRepo.ListUsers(r.Context(), params)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list users.")
		return
	}

	actorRole, _ := middleware.LiveOrgRole(r.Context(), h.adminRepo.pool, claims.UserID, claims.OrgID)
	for i := range users {
		users[i].Manageable = users[i].ID != claims.UserID && outranks(actorRole, users[i].OrgRole)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"users":               users,
		"total":               total,
		"grantable_org_roles": grantableOrgRoles(actorRole),
	})
}

// HandleGetUser returns a single tenant member for the user detail page.
//
// GET /api/admin/rbac/users/{userID}
func (h *Handler) HandleGetUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	user, err := h.adminRepo.GetUser(r.Context(), userID, claims.OrgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "User not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load user.")
		return
	}

	actorRole, _ := middleware.LiveOrgRole(r.Context(), h.adminRepo.pool, claims.UserID, claims.OrgID)
	user.Manageable = user.ID != claims.UserID && outranks(actorRole, user.OrgRole)
	user.GrantableOrgRoles = grantableOrgRoles(actorRole)

	httputil.WriteJSON(w, http.StatusOK, user)
}

// ─── User-role management ─────────────────────────────────────────────────────

// HandleGetUserRoles lists roles held by a user within the caller's tenant.
//
// GET /api/admin/rbac/users/{userID}/roles
func (h *Handler) HandleGetUserRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	roles, err := h.adminRepo.GetUserRoles(r.Context(), userID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch user roles.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"roles": roles})
}

// HandleAssignRole grants a role to a user within the caller's tenant.
//
// POST /api/admin/rbac/users/{userID}/roles
func (h *Handler) HandleAssignRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	var req AssignRoleRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.RoleID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "role_id is required.")
		return
	}

	if err := h.adminSvc.AssignRole(r.Context(), claims.UserID, claims.OrgID, userID, req.RoleID); err != nil {
		if isNotFound(err) {
			// Covers both "role not found or inactive" and "user not found
			// in this organization" — the error text already distinguishes
			// them for the caller.
			httputil.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if isForbidden(err) {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to assign role.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"message": "Role assigned."})
}

// HandleRevokeRole removes a role from a user within the caller's tenant.
//
// DELETE /api/admin/rbac/users/{userID}/roles/{roleID}
func (h *Handler) HandleRevokeRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	roleID := chi.URLParam(r, "roleID")

	if err := h.adminSvc.RevokeRole(r.Context(), claims.UserID, claims.OrgID, userID, roleID); err != nil {
		if isNotFound(err) {
			httputil.WriteError(w, http.StatusNotFound, "Assignment not found.")
			return
		}
		if isForbidden(err) {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to revoke role.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleGetUserPermissions returns the effective permission codes for any user
// within the caller's tenant. Used by the admin effective-permissions viewer.
//
// GET /api/admin/rbac/users/{userID}/permissions
func (h *Handler) HandleGetUserPermissions(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	codes, err := h.svc.GetEffectivePermissions(r.Context(), userID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch permissions.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"permissions": codes})
}

// ─── User-permission-override management ──────────────────────────────────────

// HandleGetUserPermissionOverrides lists permissions granted directly to a
// user within the caller's tenant, bypassing roles.
//
// GET /api/admin/rbac/users/{userID}/permission-overrides
func (h *Handler) HandleGetUserPermissionOverrides(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	perms, err := h.adminRepo.GetUserPermissionOverrides(r.Context(), userID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch permission overrides.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"permissions": perms})
}

// HandleGrantUserPermission grants a permission directly to a user within
// the caller's tenant, bypassing roles.
//
// POST /api/admin/rbac/users/{userID}/permission-overrides
func (h *Handler) HandleGrantUserPermission(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	var req GrantPermissionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.PermissionID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "permission_id is required.")
		return
	}

	if err := h.adminSvc.GrantUserPermission(r.Context(), claims.UserID, claims.OrgID, userID, req.PermissionID); err != nil {
		if isNotFound(err) {
			// Covers both "permission not found" and "user not found in
			// this organization" — the error text already distinguishes
			// them for the caller.
			httputil.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if isForbidden(err) {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to grant permission.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"message": "Permission granted."})
}

// HandleRevokeUserPermission removes a direct permission grant from a user
// within the caller's tenant.
//
// DELETE /api/admin/rbac/users/{userID}/permission-overrides/{permissionID}
func (h *Handler) HandleRevokeUserPermission(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	permissionID := chi.URLParam(r, "permissionID")

	if err := h.adminSvc.RevokeUserPermission(r.Context(), claims.UserID, claims.OrgID, userID, permissionID); err != nil {
		if isNotFound(err) {
			httputil.WriteError(w, http.StatusNotFound, "Permission grant not found.")
			return
		}
		if isForbidden(err) {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to revoke permission.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Account status ───────────────────────────────────────────────────────────

// HandleSetUserStatus locks or restores a platform account.
//
// This is the only writer of users.status, and the lock is real rather than
// cosmetic: every sign-in path refuses a non-active account and the
// session_version bump retires tokens already issued.
//
// PATCH /api/admin/rbac/users/{userID}/status
func (h *Handler) HandleSetUserStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	userID := chi.URLParam(r, "userID")
	var req SetUserStatusRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if !ValidUserStatus(req.Status) {
		httputil.WriteError(w, http.StatusUnprocessableEntity,
			"status must be one of: active, suspended, deactivated.")
		return
	}
	if len(req.Reason) > 500 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "reason must be 500 characters or fewer.")
		return
	}

	if err := h.adminSvc.SetUserStatus(r.Context(), claims.UserID, claims.OrgID, userID, req.Status, req.Reason); err != nil {
		if isNotFound(err) {
			httputil.WriteError(w, http.StatusNotFound, "User not found.")
			return
		}
		if isForbidden(err) {
			httputil.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to update account status.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"message": "Account status updated."})
}

// ─── Audit log ────────────────────────────────────────────────────────────────

// HandleListAudit returns a paginated audit log scoped to the caller's tenant.
//
// GET /api/admin/rbac/audit?entity_type=role&entity_id=xxx&subject_id=<user>&limit=20&offset=0
func (h *Handler) HandleListAudit(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	subjectID := h.queryString(r, "subject_id")
	if subjectID != "" && !isValidUUID(subjectID) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid subject_id.")
		return
	}

	params := ListAuditParams{
		OrgID:      claims.OrgID,
		EntityType: h.queryString(r, "entity_type"),
		EntityID:   h.queryString(r, "entity_id"),
		SubjectID:  subjectID,
		Limit:      h.queryInt(r, "limit", 20),
		Offset:     h.queryInt(r, "offset", 0),
	}

	entries, total, err := h.auditRepo.List(r.Context(), params)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch audit log.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"entries": entries,
		"total":   total,
	})
}

// HandleListUserSecurityEvents returns a member's sign-in and account-security
// trail (logins, failures, password/MFA/passkey changes, session revocations).
//
// GET /api/admin/rbac/users/{userID}/security-events?limit=25
func (h *Handler) HandleListUserSecurityEvents(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	userID := chi.URLParam(r, "userID")
	if !isValidUUID(userID) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid user id.")
		return
	}
	if _, err := h.adminRepo.GetUser(r.Context(), userID, claims.OrgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "User not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load user.")
		return
	}
	limit := h.queryInt(r, "limit", 25)
	if limit < 1 || limit > 100 {
		limit = 25
	}
	events, err := h.auditRepo.ListSecurityEvents(r.Context(), userID, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch security events.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"events": events})
}

// ─── Internal helpers ─────────────────────────────────────────────────────────

// roleAccessible returns true if a role is visible to the given org:
// system roles are always accessible; org-owned roles only if they match.
func roleAccessible(role *Role, orgID string) bool {
	if role.IsSystem {
		return true
	}
	return role.OrgID != nil && *role.OrgID == orgID
}

// isNotFound checks whether an AdminService error describes a missing entity.
func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "not found")
}

// isForbidden checks whether an AdminService error describes an authorization failure.
func isForbidden(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return errors.Is(err, ErrOutranked) || errors.Is(err, ErrNotHeld) || errors.Is(err, ErrLastOwner) || errors.Is(err, ErrOwnerOnly) ||
		strings.HasPrefix(msg, "forbidden:") ||
		strings.Contains(msg, "cannot modify") ||
		strings.Contains(msg, "cannot disable") ||
		strings.Contains(msg, "cannot enable") ||
		strings.Contains(msg, "does not belong") ||
		strings.Contains(msg, "not accessible") ||
		strings.Contains(msg, "not editable")
}

// isValidationError checks whether an error is a user-input validation failure.
func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "is required") ||
		strings.Contains(err.Error(), "already exists") ||
		errors.Is(err, errBadInput)
}

var errBadInput = errors.New("bad input")
