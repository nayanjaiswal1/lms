package profile

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/storage"
)

type ProfileHandler struct {
	handler *Handler
}

func New(pool *pgxpool.Pool, cfg *config.Config, store storage.StorageClient, certsRepo *certificates.Repo, aiProvider ai.LLMProvider) *ProfileHandler {
	repo := NewRepo(pool)
	svc := NewService(repo, store, cfg, certsRepo, aiProvider)
	h := newHandler(svc, pool)
	return &ProfileHandler{handler: h}
}

func (ph *ProfileHandler) RegisterRoutes(r chi.Router, perms *authz.Service) {
	ph.handler.perms = perms
	r.Get("/api/profile/me", ph.handler.HandleGetMyProfile)
	r.Get("/api/profile/me/overview", ph.handler.HandleGetMyOverview)
	r.Patch("/api/profile/me", ph.handler.HandleUpdateProfile)
	r.Post("/api/profile/me/avatar", ph.handler.HandleUploadAvatar)
	r.Delete("/api/profile/me/avatar", ph.handler.HandleDeleteAvatar)
	r.Get("/api/profile/me/skills", ph.handler.HandleGetMySkills)
	r.Post("/api/profile/me/skills", ph.handler.HandleAddSkill)
	r.Delete("/api/profile/me/skills/{skillID}", ph.handler.HandleRemoveSkill)
	r.Post("/api/profile/me/resume/parse", ph.handler.HandleParseResume)
	r.Get("/api/profile/user/{userID}", ph.handler.HandleGetUserProfile)
}

func (ph *ProfileHandler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/profile/public/{slug}", ph.handler.HandleGetPublicProfile)
}
