package paths

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/rewards"
)

const PermUse = "content.paths"

func New(pool *pgxpool.Pool, jobsRegistry *jobs.Registry, rewardsSvc *rewards.Service, notif *notifications.Service) *Handler {
	return NewHandler(pool, jobsRegistry, rewardsSvc, notif)
}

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
		r.Get("/api/paths/{id}/cohort", h.GetCohort)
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

func (h *Handler) RegisterOptionalAuthRoutes(r chi.Router, mw func(http.Handler) http.Handler, authzSvc *authz.Service) {
	r.With(mw, permissionIfSignedIn(authz.RequirePermission(authzSvc, PermUse))).Get("/api/paths/{slug}/items", h.GetPathItems)
}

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

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/paths/discover", h.ListDiscover)
	r.Get("/api/paths/catalog", h.ListAnonymousPaths)
	r.Post("/api/path-buddies/peek", h.PeekBuddyLink)
}
