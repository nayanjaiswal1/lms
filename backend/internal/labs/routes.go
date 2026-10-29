package labs

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/courses"
	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/storage"
	"github.com/redis/go-redis/v9"
)

// New wires the full labs dependency graph and returns the HTTP handler.
// coursesSvc completes the course module wrapping a lab once its session
// finishes. container is the lab sandbox runtime (Docker or Kubernetes) —
// selected once by the caller (internal/api/router.go) based on
// config.LabsRuntime, so both the HTTP handler and the reaper job handlers
// (internal/jobs/handlers/labs.go) share one runtime instance. repoPreparer
// is the Batch 3 lab-container auto-clone hook's optional dependency — pass
// nil when GitLab isn't configured (see RepoPreparer's own doc comment in
// service.go); internal/api/router.go passes gitlabRouter.Service() here.
// notifSvc backs notifyRepeatedProvisionFailures (see service.go).
// entitlementsSvc backs the individual-tier lab quota checks (see
// NewService's doc comment). aiProvider backs RequestHint (see service.go);
// the same "AI called once" cache/circuit-breaker rules as every other AI
// feature apply — see docs/labs.md "AI Integration".
// bundleStore is the private, never-public object store lab-kind workspace/
// grader bundles live in (storage.PrivateStore) — nil is valid (a deploy
// with no MinIO configured simply can't run lab-kind sessions; every other
// lab type is unaffected).
func New(pool *pgxpool.Pool, rdb *redis.Client, jwtSecret, jwtIssuer, pistonURL string, pistonTimeout time.Duration, snippetDailyLimit, freePoolMax int, coursesSvc *courses.Service, container ContainerRuntime, repoPreparer RepoPreparer, notifSvc *notifications.Service, entitlementsSvc *ent.Service, aiProvider ai.LLMProvider, bundleStore storage.PrivateStore, gradeTimeout time.Duration) *Handler {
	repo := NewRepo(pool)
	piston := newLabPiston(pistonURL, pistonTimeout)
	service := NewService(repo, container, rdb, pool, piston, coursesSvc, repoPreparer, notifSvc, entitlementsSvc, jwtSecret, aiProvider, bundleStore)
	service.snippetDailyLimit = snippetDailyLimit
	service.freePoolMax = freePoolMax
	service.gradeTimeout = gradeTimeout
	return NewHandler(repo, service, pool, rdb, jwtSecret, jwtIssuer, piston)
}

// RegisterRoutes mounts all student-facing lab endpoints onto the given router.
// The caller is responsible for applying RequireAuth and RequireCSRF middleware
// before this; session ownership (IDOR) is enforced inside each handler.
// Starting a session spends sandbox compute, so it is gated on practice.use,
// or courses.edit so course authors (tenant_admin holds no learner codes) can
// QA the labs they place in courses; the catalog is author-only.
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

	// Pluggable lab kinds (backend/internal/labkinds): generic across kinds.
	// The catalog is the authors' browse-all view; learners reach labs only
	// through a course, path or assignment (see Repo.CanAccessLab).
	r.With(authz.RequireAnyPermission(authzSvc, "courses.edit", "labauthor.compose")).Get("/api/labs/catalog", h.HandleCatalog)
	r.Get("/api/labs/sessions/{sessionID}/debrief", h.HandleDebrief)
	r.Post("/api/labs/sessions/{sessionID}/writeup-review", h.HandleWriteupReview)

	// Mission mode (orgs on org_settings.labs.debug_ui = "new"): start gate + activity.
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

	// Sandbox workspace: port discovery + HackerEarth-style Run/Submit.
	r.Get("/api/labs/sessions/{sessionID}/ports", h.HandleListPorts)
	r.Post("/api/labs/sessions/{sessionID}/run", h.HandleRunScript)
	r.Post("/api/labs/sessions/{sessionID}/submit", h.HandleSubmitAll)
}

// permManageOrg is the org-administration permission code gating the admin APIs.
const permManageOrg = "admin.manage_org"

// RegisterAdminRoutes mounts the /admin/labs/warm-pools and /admin/labs/usage
// APIs. Gated on admin.manage_org, the same permission that already governs
// org-wide operational settings — compute-usage reporting and warm-pool
// observability are org-scoped operational reads, not a distinct permission
// domain.
//
// Warm-pool observability is platform-wide infrastructure (one pool shared by
// every tenant), so it is platform-staff only; usage and settings stay org-scoped.
//
// Warm-pool sizing has no write endpoint: the pool is keyed by image and shared
// across every tenant, so a per-org write would let one org's admin resize
// infrastructure the others depend on. Sizing is automatic, with
// LABS_WARM_POOL_OVERRIDES as the operator-level escape hatch — see
// HandleListWarmPools.
func (h *Handler) RegisterAdminRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, permManageOrg)).Group(func(r chi.Router) {
		r.Get("/api/admin/labs/usage", h.HandleGetLabUsage)
		r.Get("/api/admin/labs/settings", h.HandleGetLabSettings)
		r.Patch("/api/admin/labs/settings", h.HandleSetLabSettings)
		r.Get("/api/admin/labs/sessions/{sessionID}/activity", h.HandleAdminActivity)
	})
	r.With(middleware.RequirePlatformStaff(h.pool)).Get("/api/admin/labs/warm-pools", h.HandleListWarmPools)
}
