package paths

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/practice"
)

// PermUse is the permission code gating the path tracker API and its MCP tools.
const PermUse = "content.paths"

func New(pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Handler {
	return NewHandler(pool, jobsRegistry)
}

// RegisterRoutes mounts the paths API onto the given router, gated on
// content.paths — the same permission code the frontend's nav entry and
// <AccessGate> already check, enforced again here since UI gates are UX, not
// security. The caller is responsible for applying RequireAuth + RequireCSRF
// before this.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/paths/public", h.ListPublicPaths)
		r.Get("/api/paths/today", h.Today)
		r.Post("/api/path-buddies/preview", h.PreviewBuddyInvite)
		r.Post("/api/path-buddies/join", h.JoinBuddyLink)
		r.Get("/api/paths/{id}/daily-log", h.GetDailyLog)
		r.Put("/api/paths/{id}/daily-log", h.PutDailyLog)
		r.Put("/api/paths/{id}/buddies/link", h.SetBuddyLink)
		r.Get("/api/paths/{id}/buddies", h.ListBuddies)
		r.Get("/api/paths/{id}/buddies/progress", h.BuddyProgress)
		r.Patch("/api/paths/{id}/buddies/{bid}", h.PatchBuddy)
		r.Post("/api/paths", h.CreatePath)
		r.Post("/api/paths/combine", h.CombinePaths)

		// Generated paths: generation spends LLM quota, hence practice.use too, and is
		// idempotent so a double submit never burns a second generation. Re-planning is deterministic
		// (no AI call), so content.paths alone gates it.
		idem := middleware.Idempotency(h.repo.pool)
		r.With(authz.RequirePermission(authzSvc, practice.PermUse), idem).Post("/api/paths/generate", h.Generate)
		r.With(authz.RequirePermission(authzSvc, practice.PermUse), idem).Post("/api/paths/{id}/regenerate", h.Regenerate)
		r.Post("/api/paths/{id}/replan", h.Replan)
		r.Post("/api/paths/{id}/fork", h.Fork)
		r.Post("/api/paths/import/excel", h.ImportExcel)
		r.Get("/api/paths/{slug}", h.GetPathPreview)
		r.Patch("/api/paths/{id}", h.UpdatePath)
		r.Delete("/api/paths/{id}", h.DeletePath)
		r.Patch("/api/paths/{id}/start", h.SetStart)
		r.Post("/api/paths/{id}/advance", h.AdvancePath)
		r.Patch("/api/paths/{id}/remind", h.SetRemind)
		r.Patch("/api/paths/{id}/groups", h.UpdateGroup)
		r.Post("/api/paths/{id}/items", h.AddItem)
		r.Patch("/api/paths/{id}/items/{itemID}", h.UpdateItem)
		r.Delete("/api/paths/{id}/items/{itemID}", h.DeleteItem)
		r.Post("/api/paths/{id}/subscribe", h.Subscribe)
		r.Delete("/api/paths/{id}/subscribe", h.Unsubscribe)

		r.Get("/api/user/paths", h.ListUserPaths)
		r.Get("/api/paths/settings", h.GetPathSettings)
		r.Put("/api/paths/settings", h.UpdatePathSettings)
		r.Get("/api/paths/preferences", h.GetPathPreferences)
		r.Put("/api/paths/preferences", h.UpdatePathPreferences)

		r.Post("/api/paths/{id}/progress/reset", h.ResetPathProgress)
		r.Post("/api/paths/{id}/progress/import", h.ImportProgress)
		r.Post("/api/progress/bulk", h.BulkProgress)
		r.Patch("/api/progress/{topic_tag}", h.PatchProgress)
		r.Post("/api/progress/{topic_tag}/reviews", h.RecordReview)
		r.Patch("/api/progress/{topic_tag}/reviews/{review_no}", h.UpdateReviewDate)
		r.Delete("/api/progress/{topic_tag}/reviews/last", h.UndoLastReview)
		r.Delete("/api/progress/{topic_tag}/reviews", h.ResetReviews)
	})
}

// RegisterOptionalAuthRoutes mounts the path items read, which serves both signed-in and anonymous
// callers — mw sets Claims in ctx when a valid session exists but never rejects the request otherwise
// (see middleware.OptionalAuth). GetPathItems itself branches on whether Claims are present: an anonymous
// caller only reads roadmaps published to Discover. A signed-in caller still needs content.paths.
func (h *Handler) RegisterOptionalAuthRoutes(r chi.Router, mw func(http.Handler) http.Handler, authzSvc *authz.Service) {
	r.With(mw, permissionIfSignedIn(authz.RequirePermission(authzSvc, PermUse))).Get("/api/paths/{slug}/items", h.GetPathItems)
}

// permissionIfSignedIn applies guard only to requests that carry Claims.
func permissionIfSignedIn(guard func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		guarded := guard(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := auth.GetClaims(r.Context()); !ok {
				next.ServeHTTP(w, r)
				return
			}
			guarded.ServeHTTP(w, r)
		})
	}
}

// RegisterPublicRoutes mounts the Discover gallery listing and the public system lists — no authentication, ever. An owner opts a
// roadmap in via is_public (PATCH /api/paths/:id, under RegisterRoutes).
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/paths/discover", h.ListDiscover)
	r.Get("/api/paths/catalog", h.ListAnonymousPaths)
	r.Post("/api/path-buddies/peek", h.PeekBuddyLink)
}
