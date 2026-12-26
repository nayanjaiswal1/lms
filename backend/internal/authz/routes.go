package authz

import "github.com/go-chi/chi/v5"

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/me/permissions", h.HandleGetMyPermissions)

	r.Route("/api/admin/rbac", func(r chi.Router) {
		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
			"admin.view_audit_log",
		)).Get("/permissions", h.HandleListPermissions)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
			"admin.view_members",
		)).Get("/roles", h.HandleListRoles)

		r.With(RequirePermission(h.svc, "admin.manage_roles")).
			Post("/roles", h.HandleCreateRole)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
		)).Get("/roles/{roleID}", h.HandleGetRole)

		r.With(RequirePermission(h.svc, "admin.manage_roles")).
			Put("/roles/{roleID}", h.HandleUpdateRole)

		r.With(RequirePermission(h.svc, "admin.manage_roles")).
			Delete("/roles/{roleID}", h.HandleDisableRole)

		r.With(RequirePermission(h.svc, "admin.manage_roles")).
			Delete("/roles/{roleID}/permanent", h.HandleDeleteRole)

		r.With(RequirePermission(h.svc, "admin.manage_roles")).
			Post("/roles/{roleID}/enable", h.HandleEnableRole)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
		)).Get("/roles/{roleID}/permissions", h.HandleGetRolePermissions)

		r.With(RequirePermission(h.svc, "admin.manage_permissions")).
			Put("/roles/{roleID}/permissions", h.HandleSetRolePermissions)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users", h.HandleListUsers)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users/{userID}", h.HandleGetUser)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users/{userID}/roles", h.HandleGetUserRoles)

		r.With(RequirePermission(h.svc, "admin.manage_members")).
			Post("/users/{userID}/roles", h.HandleAssignRole)

		r.With(RequirePermission(h.svc, "admin.manage_members")).
			Delete("/users/{userID}/roles/{roleID}", h.HandleRevokeRole)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users/{userID}/permissions", h.HandleGetUserPermissions)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users/{userID}/permission-overrides", h.HandleGetUserPermissionOverrides)

		r.With(RequirePermission(h.svc, "admin.manage_members", "admin.manage_permissions")).
			Post("/users/{userID}/permission-overrides", h.HandleGrantUserPermission)

		r.With(RequirePermission(h.svc, "admin.manage_members", "admin.manage_permissions")).
			Delete("/users/{userID}/permission-overrides/{permissionID}", h.HandleRevokeUserPermission)

		r.With(RequirePermission(h.svc, "admin.manage_members")).
			Patch("/users/{userID}/status", h.HandleSetUserStatus)

		r.With(RequirePermission(h.svc, "admin.view_audit_log")).
			Get("/users/{userID}/security-events", h.HandleListUserSecurityEvents)

		r.With(RequirePermission(h.svc, "admin.view_audit_log")).
			Get("/audit", h.HandleListAudit)

		r.With(RequirePermission(h.svc, "admin.view_audit_log")).
			Get("/audit/actions", h.HandleListAuditActions)
	})
}
