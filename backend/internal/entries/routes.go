package entries

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/llm"
)

const PermUse = "content.entries"

func New(pool *pgxpool.Pool, provider llm.LLMProvider) *Handler {
	return NewHandler(pool, provider)
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/entries", h.ListEntries)
		r.Get("/api/entries/categories", h.ListCategories)
		r.Post("/api/entries", h.CreateEntry)
		r.Post("/api/entries/structure", h.StructureEntry)
		r.Get("/api/entries/{id}", h.GetEntry)
		r.Patch("/api/entries/{id}", h.UpdateEntry)
		r.Post("/api/entries/{id}/merge", h.MergeEntries)
		r.Get("/api/entries/{id}/versions", h.ListVersions)
		r.Post("/api/entries/{id}/versions/{version}/restore", h.RestoreVersion)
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
