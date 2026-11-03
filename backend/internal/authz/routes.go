package authz

import "github.com/go-chi/chi/v5"

// RegisterRoutes mounts all RBAC routes onto the given router.
// The router must already have RequireAuth + RequireCSRF applied by the caller.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// Current user's own permissions — no extra permission guard; every
	// authenticated user is allowed to read their own permission set.
	r.Get("/api/me/permissions", h.HandleGetMyPermissions)

	// Admin RBAC management — all sub-routes are protected by at least one
	// of the admin permission codes via per-route RequirePermission/
	// RequireAnyPermission middleware.
	r.Route("/api/admin/rbac", func(r chi.Router) {
		// Permission catalogue — read-only, visible to roles/permissions/audit
		// admins; view_members (mentor, instructor) does not expose it.
		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
			"admin.view_audit_log",
		)).Get("/permissions", h.HandleListPermissions)

		// ── Roles ────────────────────────────────────────────────────────────
		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
			"admin.view_members", // Users page role filter: names/ids only, see HandleListRoles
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
			Post("/roles/{roleID}/enable", h.HandleEnableRole)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_roles",
			"admin.manage_permissions",
		)).Get("/roles/{roleID}/permissions", h.HandleGetRolePermissions)

		r.With(RequirePermission(h.svc, "admin.manage_permissions")).
			Put("/roles/{roleID}/permissions", h.HandleSetRolePermissions)

		// ── Users ──────────────────────────────────────────────────────────────
		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users", h.HandleListUsers)

		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users/{userID}", h.HandleGetUser)

		// ── User-role management ──────────────────────────────────────────────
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

		// ── User-permission overrides ──────────────────────────────────────────
		// Direct per-user grants that bypass roles entirely — a stricter guard
		// than plain role assignment: granting skips the curation a role
		// provides, so both codes are required, not just admin.manage_members.
		r.With(RequireAnyPermission(h.svc,
			"admin.manage_members",
			"admin.view_members",
		)).Get("/users/{userID}/permission-overrides", h.HandleGetUserPermissionOverrides)

		r.With(RequirePermission(h.svc, "admin.manage_members", "admin.manage_permissions")).
			Post("/users/{userID}/permission-overrides", h.HandleGrantUserPermission)

		r.With(RequirePermission(h.svc, "admin.manage_members", "admin.manage_permissions")).
			Delete("/users/{userID}/permission-overrides/{permissionID}", h.HandleRevokeUserPermission)

		// ── Account status ────────────────────────────────────────────────────
		// Locking an account cuts off every sign-in path and kills live
		// sessions, so it is gated on manage_members rather than the softer
		// view_members that the read endpoints accept.
		r.With(RequirePermission(h.svc, "admin.manage_members")).
			Patch("/users/{userID}/status", h.HandleSetUserStatus)

		r.With(RequirePermission(h.svc, "admin.view_audit_log")).
			Get("/users/{userID}/security-events", h.HandleListUserSecurityEvents)

		// ── Audit log ─────────────────────────────────────────────────────────
		r.With(RequirePermission(h.svc, "admin.view_audit_log")).
			Get("/audit", h.HandleListAudit)
	})
}
