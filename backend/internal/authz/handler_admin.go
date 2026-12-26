package authz

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
)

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

type roleChoice struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MemberCount int    `json:"member_count"`
}

type roleWithCount struct {
	Role
	MemberCount int `json:"member_count"`
}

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
	counts, err := h.adminRepo.RoleMemberCounts(r.Context(), claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list roles.")
		return
	}
	if !full {
		choices := make([]roleChoice, 0, len(roles))
		for _, role := range roles {
			choices = append(choices, roleChoice{ID: role.ID, Name: role.Name, MemberCount: counts[role.ID]})
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"roles": choices, "total": total})
		return
	}

	withCounts := make([]roleWithCount, 0, len(roles))
	for _, role := range roles {
		withCounts = append(withCounts, roleWithCount{Role: role, MemberCount: counts[role.ID]})
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"roles": withCounts,
		"total": total,
	})
}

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
		if writeRoleRuleError(w, err) {
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to create role.")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"role": role})
}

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
		httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"role": role})
}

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
	if writeRoleRuleError(w, err) {
		return
	}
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

func writeRoleRuleError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, ErrRoleName):
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"name": "Use lower-case letters, numbers and hyphens, like content-reviewer."})
	case errors.Is(err, ErrRoleNameTaken):
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"name": "A role with this name already exists."})
	case errors.Is(err, ErrRoleInUse):
		httputil.WriteError(w, http.StatusConflict, "People still have this role. Take it away from them first, or disable it.")
	default:
		return false
	}
	return true
}

func (h *Handler) HandleDeleteRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if err := h.adminSvc.DeleteRole(r.Context(), claims.UserID, claims.OrgID, chi.URLParam(r, "roleID")); err != nil {
		switch {
		case writeRoleRuleError(w, err):
		case isNotFound(err):
			httputil.WriteError(w, http.StatusNotFound, "Role not found.")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to delete role.")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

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

func (h *Handler) HandleGetRolePermissions(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) HandleListUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	sort := h.queryString(r, "sort")
	if _, ok := userSortColumns[sort]; sort != "" && !ok {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid sort.")
		return
	}
	dir := h.queryString(r, "dir")
	if dir != "" && dir != "asc" && dir != "desc" {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid dir.")
		return
	}
	params := ListUsersParams{
		OrgID:  claims.OrgID,
		Search: h.queryString(r, "search"),
		Status: h.queryString(r, "status"),
		Role:   h.queryString(r, "role"),
		Sort:   sort,
		Desc:   dir == "desc",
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

	actorID := h.queryString(r, "actor_id")
	if actorID != "" && !isValidUUID(actorID) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid actor_id.")
		return
	}

	params := ListAuditParams{
		OrgID:      claims.OrgID,
		EntityType: h.queryString(r, "entity_type"),
		EntityID:   h.queryString(r, "entity_id"),
		SubjectID:  subjectID,
		Action:     h.queryString(r, "action"),
		ActorID:    actorID,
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

func (h *Handler) HandleListAuditActions(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	actions, err := h.auditRepo.ListActions(r.Context(), claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch audit actions.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"actions": actions})
}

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

func roleAccessible(role *Role, orgID string) bool {
	if role.IsSystem {
		return true
	}
	return role.OrgID != nil && *role.OrgID == orgID
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "not found")
}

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
