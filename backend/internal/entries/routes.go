package entries

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
)

// PermUse is the permission code gating the entries API (learning journal and
// diary) and its MCP tools.
const PermUse = "content.entries"

// New builds the fully-wired entries handler.
func New(pool *pgxpool.Pool, provider ai.LLMProvider) *Handler {
	return NewHandler(pool, provider)
}

// RegisterRoutes mounts the entries API onto the given router, gated on
// content.entries, enforced server-side regardless of what the frontend
// nav/UI already checks. The caller is responsible for applying
// RequireAuth + RequireCSRF before this. Static segments (categories,
// structure, diary) take priority over {id} in chi.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/entries", h.ListEntries)
		r.Get("/api/entries/categories", h.ListCategories)
		r.Post("/api/entries", h.CreateEntry)
		r.Post("/api/entries/structure", h.StructureEntry)
		r.Get("/api/entries/{id}", h.GetEntry)
		r.Patch("/api/entries/{id}", h.UpdateEntry)
		r.Post("/api/entries/{id}/merge", h.MergeEntries)
		r.Delete("/api/entries/{id}", h.DeleteEntry)

		r.Get("/api/entries/diary", h.ListDiary)
		r.Get("/api/entries/diary/today", h.GetDiaryToday)
		r.Get("/api/entries/diary/{date}", h.GetDiaryDay)
		r.Patch("/api/entries/diary/{date}", h.UpdateDiaryDay)
		r.Post("/api/entries/diary/{date}/analyze/preview", h.AnalyzePreview)
		r.Post("/api/entries/diary/{date}/analyze/apply", h.AnalyzeApply)
		r.Post("/api/entries/diary/{date}/fix-english", h.FixEnglish)
	})
}
