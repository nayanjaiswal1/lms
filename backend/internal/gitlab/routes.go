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
	"github.com/nayanjaiswal1/kit/secrets"
	"net/http"
)

func New(pool *pgxpool.Pool, cfg *config.Config, vault *secrets.Vault, jobsRegistry *jobs.Registry, notifSvc *notifications.Service, aiProvider ai.LLMProvider, groupsSvc *groups.Service) *Handler {
	service := NewService(pool, cfg, vault, jobsRegistry, notifSvc, aiProvider)
	service.groups = groupsSvc
	return NewHandler(service)
}

func (h *Handler) Service() *Service {
	return h.service
}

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

		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/template-sync", h.TemplateSync)
		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/originality", h.RequestOriginalityScan)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/originality", h.ListOriginalityReports)

		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/teams", h.ListTeams)
		r.With(onProject(paramTeam)).Post("/api/group-projects/teams/{teamID}/reprovision", h.ReprovisionTeam)
		r.With(onProject(paramTeam)).Post("/api/group-projects/teams/{teamID}/handoff", h.RequestHandoff)

		r.With(onProject(paramProject)).Post("/api/group-projects/{projectID}/checkpoints", h.CreateCheckpoint)
		r.With(onProject(paramProject)).Get("/api/group-projects/{projectID}/checkpoints", h.ListCheckpoints)
		r.With(onProject(paramCheckpoint)).Patch("/api/group-projects/checkpoints/{checkpointID}", h.UpdateCheckpoint)
		r.With(onProject(paramCheckpoint)).Delete("/api/group-projects/checkpoints/{checkpointID}", h.DeleteCheckpoint)

		r.With(onProject(paramCheckpoint)).Get("/api/group-projects/checkpoints/{checkpointID}/submissions", h.ListSubmissions)
		r.With(onProject(paramCheckpoint)).Patch("/api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/grade", h.GradeSubmission)
		r.With(onProject(paramCheckpoint)).Post("/api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/merge", h.MergeSubmission)
		r.With(onProject(paramCheckpoint)).Post("/api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/comment", h.CommentOnSubmission)

		r.With(onProject(paramCheckpoint)).Get("/api/group-projects/checkpoints/{checkpointID}/proposals", h.ListAllDesignProposals)
		r.With(onProject(paramProposal)).Post("/api/group-projects/proposals/{proposalID}/accept", h.AcceptDesignProposal)
	})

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

func (h *Handler) RegisterPublicRoutes(r chi.Router, optionalAuth func(http.Handler) http.Handler) {
	r.With(optionalAuth).Get("/api/gitlab/callback", h.Callback)
	r.Post("/api/gitlab/webhook", h.Webhook)
}
