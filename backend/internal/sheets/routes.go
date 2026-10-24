package sheets

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
)

// PermUse is the permission code gating the sheet tracker API and its MCP tools.
const PermUse = "content.sheets"

func New(pool *pgxpool.Pool) *Handler {
	return NewHandler(pool)
}

// RegisterRoutes mounts the sheets API onto the given router, gated on
// content.sheets — the same permission code the frontend's nav entry and
// <AccessGate> already check, enforced again here since UI gates are UX, not
// security. The caller is responsible for applying RequireAuth + RequireCSRF
// before this.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/sheets/public", h.ListPublicSheets)
		r.Post("/api/sheets", h.CreateSheet)
		r.Post("/api/sheets/combine", h.CombineSheets)
		r.Post("/api/sheets/import/excel", h.ImportExcel)
		r.Get("/api/sheets/{slug}", h.GetSheetPreview)
		r.Patch("/api/sheets/{id}", h.UpdateSheet)
		r.Delete("/api/sheets/{id}", h.DeleteSheet)
		r.Get("/api/sheets/{slug}/items", h.GetSheetItems)
		r.Post("/api/sheets/{id}/items", h.AddItem)
		r.Patch("/api/sheets/{id}/items/{itemID}", h.UpdateItem)
		r.Delete("/api/sheets/{id}/items/{itemID}", h.DeleteItem)
		r.Post("/api/sheets/{id}/subscribe", h.Subscribe)
		r.Delete("/api/sheets/{id}/subscribe", h.Unsubscribe)

		r.Get("/api/user/sheets", h.ListUserSheets)
		r.Get("/api/sheets/settings", h.GetSheetSettings)
		r.Put("/api/sheets/settings", h.UpdateSheetSettings)
		r.Get("/api/sheets/preferences", h.GetSheetPreferences)
		r.Put("/api/sheets/preferences", h.UpdateSheetPreferences)

		r.Post("/api/progress/bulk", h.BulkProgress)
		r.Patch("/api/progress/{topic_tag}", h.PatchProgress)
		r.Post("/api/progress/{topic_tag}/reviews", h.RecordReview)
		r.Patch("/api/progress/{topic_tag}/reviews/{review_no}", h.UpdateReviewDate)
		r.Delete("/api/progress/{topic_tag}/reviews/last", h.UndoLastReview)
		r.Delete("/api/progress/{topic_tag}/reviews", h.ResetReviews)
	})
}
