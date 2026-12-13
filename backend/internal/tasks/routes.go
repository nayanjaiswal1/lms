package tasks

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
)

const PermUse = "content.tasks"

func New(pool *pgxpool.Pool) *Handler {
	return NewHandler(pool)
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/tasks/now", h.GetNow)
		r.Get("/api/tasks/inbox", h.GetInbox)
		r.Get("/api/tasks/open", h.GetOpen)
		r.Get("/api/tasks/plan/today", h.GetPlanToday)
		r.Get("/api/tasks/plan/day", h.GetDayPlan)
		r.Get("/api/tasks/archive/decayed", h.GetDecayed)
		r.Get("/api/tasks/recap/weekly", h.GetWeeklyRecap)
		r.Post("/api/tasks", h.CaptureTask)
		r.Post("/api/tasks/plan/today", h.PostPlanToday)
		r.Post("/api/tasks/{id}/stuck", h.StuckTask)
		r.Post("/api/tasks/{id}/breakdown", h.ProposeBreakdown)
		r.Post("/api/tasks/{id}/breakdown/confirm", h.ConfirmBreakdown)
		r.Patch("/api/tasks/{id}", h.PatchTask)
		r.Delete("/api/tasks/{id}", h.DeleteTask)
		r.Put("/api/tasks/me/energy", h.PutEnergy)

		r.Get("/api/tasks/board", h.GetBoard)
		r.Post("/api/tasks/{id}/links", h.CreateLink)
		r.Delete("/api/tasks/links/{linkID}", h.DeleteLink)
		r.Get("/api/tasks/templates", h.ListTemplates)
		r.Post("/api/tasks/templates", h.CreateTemplate)
		r.Post("/api/tasks/templates/{id}/instantiate", h.InstantiateTemplate)
	})
}
