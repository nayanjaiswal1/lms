package gitlab

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/secrets"
	"net/http"
)

// New builds the fully-wired gitlab Handler from the shared pool, config,
// secrets vault, jobs registry, notifications service, and AI provider.
// vault must be the same instance shared with the rest of the app (see
// internal/api/router.go) so tokens encrypted here decrypt correctly
// wherever else they're read (e.g. the token-refresh job in
// cmd/server/main.go, built as its own standalone gitlab.Service the same
// way assessment.New's job-only instance is built there). jobsRegistry is
// used by Batch 2's provisioning/roster-sync flows to enqueue
// gitlab.provision_team/gitlab.sync_members jobs. notifSvc is Batch 5's
// generic notifications domain (internal/notifications), used by
// service_checkpoint.go/service_webhook.go's peer-review and CI-alert flows.
// aiProvider is Batch 8's AI MR reviewer dependency.
func New(pool *pgxpool.Pool, cfg *config.Config, vault *secrets.Vault, jobsRegistry *jobs.Registry, notifSvc *notifications.Service, aiProvider ai.LLMProvider, groupsSvc *groups.Service) *Handler {
	service := NewService(pool, cfg, vault, jobsRegistry, notifSvc, aiProvider)
	service.groups = groupsSvc
	return NewHandler(service)
}

// Service exposes the built *gitlab.Service so a sibling domain can consume
// it as an optional dependency without gitlab importing that domain back —
// e.g. internal/api/router.go passes this into labs.New's RepoPreparer slot
// for the Batch 3 lab-container auto-clone hook. Mirrors authz.Handler's own
// Service() accessor (internal/authz/handler.go), already used the same way
// for calendarRouter/mentoringRouter's *.Service field.
func (h *Handler) Service() *Service {
	return h.service
}

// RegisterRoutes mounts the authenticated gitlab API onto the given router.
// The caller is responsible for applying RequireAuth + RequireCSRF before
// this. Installation management holds instance tokens, so it is owner-only
// (admin.manage_security); connect/status/disconnect is
// any authenticated org member managing their own personal connection;
// the projects/teams provisioning surface (Batch 2) is staff (admin or
// instructor) — these are day-to-day teaching operations, not admin-only
// org configuration, per kind-herding-cookie.md §2's routes table.
func (h *Handler) RegisterRoutes(r chi.Router, perms *authz.Service) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, "admin.manage_security"))

		r.Get("/api/gitlab/installations", h.InstallationsList)
		r.Post("/api/gitlab/installations", h.InstallationsCreate)
		r.Patch("/api/gitlab/installations/{installationID}", h.InstallationUpdate)
		r.Delete("/api/gitlab/installations/{installationID}", h.InstallationDelete)
		r.Post("/api/gitlab/installations/{installationID}/verify", h.InstallationVerify)
		r.Post("/api/gitlab/installations/{installationID}/set-default", h.InstallationSetDefault)

		r.Get("/api/gitlab/org-config", h.OrgConfigGet)
		r.Put("/api/gitlab/org-config", h.OrgConfigPut)
	})

	r.Get("/api/gitlab/connect", h.Connect)
	r.Get("/api/gitlab/status", h.Status)
	r.Post("/api/gitlab/disconnect", h.Disconnect)

	// Planning & task board moved to the workspace package — it now serves
	// real assigned work items instead of embedded fixtures (see
	// workspace/handler_planning.go, workspace/routes.go).

	// Project routes. Every route that names a project, team, checkpoint or
	// proposal also checks the caller's access to the owning project's group
	// (RequireProjectAccess): managers pass everywhere, mentors only on the
	// groups they mentor, and group-less workspace-origin projects are
	// manager-only.
	svc := h.service
	inGroup := svc.groups.RequireAccess(groups.LevelMentor)
	onProject := func(param string) func(http.Handler) http.Handler {
		return svc.RequireProjectAccess(param, groups.LevelMentor)
	}

	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, "projects.manage"))

		r.With(inGroup).Post("/api/groups/{groupID}/projects", h.CreateAssignment)

		r.With(onProject(paramProject)).Patch("/api/group-projects/{projectID}", h.UpdateAssignment)
		r.With(onProject(paramProject)).Delete("/api/group-projects/{projectID}", h.DeleteAssignment)
		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/publish", h.PublishAssignment)
		r.With(onProject(paramProject)).Put("/api/group-projects/{projectID}/installation", h.SetAssignmentInstallation)

		// Mid-project template updates + cross-team originality scan —
		// instructor-triggered.
		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/template-sync", h.TemplateSync)
		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/originality", h.RequestOriginalityScan)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/originality", h.ListOriginalityReports)

		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/teams", h.ListTeams)
		r.With(onProject(paramTeam)).Post("/api/group-projects/teams/{teamID}/reprovision", h.ReprovisionTeam)
		r.With(onProject(paramTeam)).Post("/api/group-projects/teams/{teamID}/handoff", h.RequestHandoff)

		// Checkpoints + peer-review submissions — staff.
		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/checkpoints", h.CreateCheckpoint)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/checkpoints", h.ListCheckpoints)
		r.With(onProject(paramCheckpoint)).Patch("/api/group-projects/checkpoints/{checkpointID}", h.UpdateCheckpoint)
		r.With(onProject(paramCheckpoint)).Delete("/api/group-projects/checkpoints/{checkpointID}", h.DeleteCheckpoint)

		r.With(onProject(paramCheckpoint)).Get("/api/group-projects/checkpoints/{checkpointID}/submissions", h.ListSubmissions)
		r.With(onProject(paramCheckpoint)).Patch("/api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/grade", h.GradeSubmission)
		r.With(onProject(paramCheckpoint)).Post("/api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/merge", h.MergeSubmission)
		r.With(onProject(paramCheckpoint)).Post("/api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/comment", h.CommentOnSubmission)

		// Settling a design/architecture review checkpoint — staff makes the
		// final call, same split as grade/merge above. The cross-team proposal
		// listing lives here too (not with the team-scoped one) since staff are
		// never project_team_members themselves.
		r.With(onProject(paramCheckpoint)).Get("/api/group-projects/checkpoints/{checkpointID}/proposals", h.ListAllDesignProposals)
		r.With(onProject(paramProposal)).Post("/api/group-projects/proposals/{proposalID}/accept", h.AcceptDesignProposal)
	})

	// Reads for staff and mentors (mentoring.view_students): the project lists,
	// one project, and its dashboards. Day-to-day teaching visibility, so
	// mentors get it too, but only for the projects of groups they mentor.
	r.Group(func(r chi.Router) {
		r.Use(authz.RequireAnyPermission(perms, "projects.manage", "mentoring.view_students"))

		r.Get("/api/group-projects", h.ListAssignments)
		r.With(inGroup).Get("/api/groups/{groupID}/projects", h.ListGroupAssignments)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}", h.GetAssignment)

		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/dashboard", h.GetAssignmentDashboard)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/burndown", h.GetAssignmentBurndown)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/leaderboard", h.GetAssignmentLeaderboard)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/ownership", h.GetAssignmentOwnership)
	})
}

// RegisterPublicRoutes mounts the OAuth callback — authenticated via the
// gitlab_oauth_states row matched by the state param plus the session cookie
// (SameSite=Lax rides the top-level redirect back; optionalAuth only loads
// the claims, Callback rejects a missing or mismatched user) — and the
// Batch 3 webhook receiver, authenticated via X-Gitlab-Token instead
// (see handler_webhook.go).
func (h *Handler) RegisterPublicRoutes(r chi.Router, optionalAuth func(http.Handler) http.Handler) {
	r.With(optionalAuth).Get("/api/gitlab/callback", h.Callback)
	r.Post("/api/gitlab/webhook", h.Webhook)
}
