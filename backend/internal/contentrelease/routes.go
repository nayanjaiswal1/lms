package contentrelease

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
)

// RegisterRoutes mounts the content-release API. The parent router must
// already have RequireAuth and RequireCSRF applied. Every route acts on the
// org in the path, so access is checked against that org's permissions.
func (h *Handler) RegisterRoutes(r chi.Router, perms *authz.Service, pool *pgxpool.Pool) {
	r.Route("/api/orgs/{id}/content", func(r chi.Router) {
		r.Use(apimiddleware.RequireOrgMember(pool))

		r.With(authz.RequireOrgCtxPermission(perms, PermissionRead)).Get("/releases", h.List)
		r.With(authz.RequireOrgCtxPermission(perms, PermissionRead)).Get("/releases/{releaseID}/verify", h.VerifyStatus)

		r.Group(func(r chi.Router) {
			r.Use(authz.RequireOrgCtxPermission(perms, PermissionImport))
			r.Post("/imports", h.Import)
			r.Post("/releases/{releaseID}/verify", h.Verify)
			r.Post("/releases/{releaseID}/yank", h.Yank)
			r.Put("/courses/{courseID}/pin", h.Pin)
			r.Post("/releases/{releaseID}/submit", h.Submit)
		})

		r.Group(func(r chi.Router) {
			r.Use(authz.RequireOrgCtxPermission(perms, PermissionApprove))
			r.Get("/approvals/pending", h.ListPending)
			r.Post("/releases/{releaseID}/approve", h.Approve)
			r.Post("/releases/{releaseID}/reject", h.Reject)
		})
	})
}
