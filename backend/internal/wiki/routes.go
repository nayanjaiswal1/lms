package wiki

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Router struct {
	handler *Handler
	pool    *pgxpool.Pool
}

func New(pool *pgxpool.Pool, coursesRepo *courses.Repo) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, coursesRepo)
	return &Router{handler: newHandler(service, pool), pool: pool}
}

const PermAccess = "content.wiki"

func IsProjectMember(ctx context.Context, pool *pgxpool.Pool, userID, orgID string) (bool, error) {
	return authz.NewRepo(pool).IsProjectMember(ctx, userID, orgID)
}

func requireWikiOrProjectAccess(authzSvc *authz.Service, pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}
			if has, err := authzSvc.HasPermission(r.Context(), claims.UserID, claims.OrgID, PermAccess); err == nil && has {
				next.ServeHTTP(w, r)
				return
			}
			if member, err := IsProjectMember(r.Context(), pool, claims.UserID, claims.OrgID); err == nil && member {
				next.ServeHTTP(w, r)
				return
			}
			httputil.WriteError(w, http.StatusForbidden, "You do not have permission to perform this action.")
		})
	}
}

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	rt.handler.perms = authzSvc
	r.With(requireWikiOrProjectAccess(authzSvc, rt.pool)).Group(func(r chi.Router) {
		r.Get("/api/wiki/spaces", rt.handler.ListSpaces)
		r.Post("/api/wiki/spaces", rt.handler.CreateSpace)
		r.Get("/api/wiki/spaces/{slug}", rt.handler.GetSpace)
		r.Patch("/api/wiki/spaces/{id}", rt.handler.UpdateSpace)
		r.With(authz.RequirePermission(authzSvc, PermModerate)).Delete("/api/wiki/spaces/{id}", rt.handler.DeleteSpace)

		r.Get("/api/wiki/spaces/{spaceID}/pages", rt.handler.GetPageTree)
		r.Post("/api/wiki/spaces/{spaceID}/pages", rt.handler.CreatePage)

		r.Get("/api/wiki/pages/{id}", rt.handler.GetPage)
		r.Patch("/api/wiki/pages/{id}", rt.handler.UpdatePage)
		r.Delete("/api/wiki/pages/{id}", rt.handler.DeletePage)

		r.Get("/api/wiki/pages/{id}/okf", rt.handler.GetPageOKF)
		r.Put("/api/wiki/pages/{id}/okf", rt.handler.UpdatePageOKF)
		r.Get("/api/wiki/spaces/{slug}/okf", rt.handler.GetSpaceOKF)

		r.Get("/api/wiki/pages/{id}/versions", rt.handler.ListVersions)
		r.Get("/api/wiki/pages/{id}/versions/{version}", rt.handler.GetVersion)
		r.Post("/api/wiki/pages/{id}/versions/{version}/restore", rt.handler.RestoreVersion)

		r.Get("/api/wiki/pages/{id}/comments", rt.handler.ListComments)
		r.Post("/api/wiki/pages/{id}/comments", rt.handler.CreateComment)
		r.Patch("/api/wiki/comments/{id}", rt.handler.UpdateComment)
		r.Delete("/api/wiki/comments/{id}", rt.handler.DeleteComment)

		r.Get("/api/wiki/templates", rt.handler.ListTemplates)
		r.Post("/api/wiki/templates", rt.handler.CreateTemplate)
		r.Delete("/api/wiki/templates/{id}", rt.handler.DeleteTemplate)

		r.Get("/api/wiki/search", rt.handler.Search)
	})
}
