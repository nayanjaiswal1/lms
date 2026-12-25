package labs

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/storage"
	"github.com/redis/go-redis/v9"
)

func New(pool *pgxpool.Pool, rdb *redis.Client, jwtSecret, jwtIssuer, pistonURL string, pistonTimeout time.Duration, snippetDailyLimit, freePoolMax int, coursesSvc *courses.Service, container ContainerRuntime, repoPreparer RepoPreparer, notifSvc *notifications.Service, entitlementsSvc *ent.Service, aiProvider llm.LLMProvider, bundleStore storage.PrivateStore, gradeTimeout time.Duration) *Handler {
	repo := NewRepo(pool)
	piston := newLabPiston(pistonURL, pistonTimeout)
	service := NewService(repo, container, rdb, pool, piston, coursesSvc, repoPreparer, notifSvc, entitlementsSvc, jwtSecret, aiProvider, bundleStore)
	service.snippetDailyLimit = snippetDailyLimit
	service.freePoolMax = freePoolMax
	service.gradeTimeout = gradeTimeout
	return NewHandler(repo, service, pool, rdb, jwtSecret, jwtIssuer, piston)
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	usePractice := authz.RequireAnyPermission(authzSvc, practice.PermUse, "courses.edit", "labauthor.compose")
	r.Get("/api/labs/{labID}", h.HandleGetLab)
	r.Get("/api/modules/{moduleID}/lab", h.HandleGetLabByModule)
	r.With(usePractice).Post("/api/labs/{labID}/sessions", h.HandleStartSession)
	r.Get("/api/labs/sessions/active", h.HandleListActiveSessions)
	r.Get("/api/labs/sessions/{sessionID}", h.HandleGetSession)
	r.Get("/api/labs/sessions/{sessionID}/events", h.HandleSessionEvents)
	r.Post("/api/labs/sessions/{sessionID}/ws-token", h.HandleMintWSToken)
	r.Post("/api/labs/sessions/{sessionID}/reset", h.HandleResetSession)
	r.Post("/api/labs/sessions/{sessionID}/end", h.HandleEndSession)
	r.Post("/api/labs/sessions/{sessionID}/tasks/{taskID}/verify", h.HandleVerifyTask)
	r.Post("/api/labs/sessions/{sessionID}/tasks/{taskID}/hint", h.HandleHint)
	r.Post("/api/labs/run", h.HandleRunSnippet)

	r.With(authz.RequireAnyPermission(authzSvc, "courses.edit", "labauthor.compose")).Get("/api/labs/catalog", h.HandleCatalog)
	r.Get("/api/labs/sessions/{sessionID}/debrief", h.HandleDebrief)
	r.Post("/api/labs/sessions/{sessionID}/writeup-review", h.HandleWriteupReview)

	r.Post("/api/labs/sessions/{sessionID}/mission/start", h.HandleStartMission)
	r.Post("/api/labs/sessions/{sessionID}/activity", h.HandleRecordActivity)
	r.Get("/api/labs/sessions/{sessionID}/activity", h.HandleGetActivity)

	r.Get("/api/labs/sessions/{sessionID}/files", h.HandleListFiles)
	r.Get("/api/labs/sessions/{sessionID}/files/read", h.HandleReadFile)
	r.Put("/api/labs/sessions/{sessionID}/files", h.HandleWriteFile)
	r.Post("/api/labs/sessions/{sessionID}/files/mkdir", h.HandleCreateDirectory)
	r.Post("/api/labs/sessions/{sessionID}/files/rename", h.HandleRenameFile)
	r.Delete("/api/labs/sessions/{sessionID}/files", h.HandleDeleteFile)
	r.Post("/api/labs/sessions/{sessionID}/files/validate", h.HandleValidateFile)
	r.Get("/api/labs/sessions/{sessionID}/resources", h.HandleGetResources)

	r.Get("/api/labs/sessions/{sessionID}/ports", h.HandleListPorts)
	r.Post("/api/labs/sessions/{sessionID}/run", h.HandleRunScript)
	r.Post("/api/labs/sessions/{sessionID}/submit", h.HandleSubmitAll)

	share := &shareHandler{svc: NewShareService(h.pool, h.rdb, authzSvc, h.service.bundleStore, h.service.notifications, h.jwtSecret, h.jwtIssuer)}
	share.register(r, authzSvc)
}

const permManageOrg = "admin.manage_org"

func (h *Handler) RegisterAdminRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, permManageOrg)).Group(func(r chi.Router) {
		r.Get("/api/admin/labs/usage", h.HandleGetLabUsage)
		r.Get("/api/admin/labs/scores/export.csv", h.HandleExportLabScores)
		r.Get("/api/admin/labs/settings", h.HandleGetLabSettings)
		r.Patch("/api/admin/labs/settings", h.HandleSetLabSettings)
		r.Get("/api/admin/labs/sessions/{sessionID}/activity", h.HandleAdminActivity)
	})
	r.With(middleware.RequirePlatformStaff(h.pool)).Get("/api/admin/labs/warm-pools", h.HandleListWarmPools)
}
