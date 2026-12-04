package workspace

import (
	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/middleware"
)

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	pool := h.service.repo.Pool()

	idem := middleware.Idempotency(pool)
	gate := func(r chi.Router, min string, allowedStatuses ...string) {
		r.Use(RequireProjectRole(pool, h.perms, min))
		if len(allowedStatuses) > 0 {
			r.Use(ProjectStatusGate(allowedStatuses...))
		}
	}

	r.With(authz.RequirePermission(authzSvc, PermProjectsCreate)).Post("/api/workspaces", h.CreateProject)
	r.Get("/api/workspaces", h.ListProjects)
	r.Get("/api/workspaces/invitations", h.ListMyInvitations)

	r.Get("/api/workspaces/discover", h.Discover)
	r.Post("/api/workspaces/{workspaceID}/interest", h.ApplyInterest)
	r.Delete("/api/workspaces/{workspaceID}/interest", h.WithdrawInterest)
	r.Get("/api/my/workspace-interests", h.ListMyInterests)
	r.Post("/api/workspaces/{workspaceID}/membership/respond", h.RespondToInvite)

	r.Get("/api/gitlab/planning/board", h.PlanningBoard)
	r.Get("/api/gitlab/planning/issues", h.PlanningIssues)

	r.Group(func(r chi.Router) {
		gate(r, RoleViewer)
		r.Get("/api/workspaces/{workspaceID}", h.GetProject)
		r.Get("/api/workspaces/{workspaceID}/requirement", h.GetRequirement)
		r.Get("/api/workspaces/{workspaceID}/members", h.ListMembers)
		r.Get("/api/workspaces/{workspaceID}/tracks", h.ListTracks)
		r.Get("/api/workspaces/{workspaceID}/onboarding", h.ListOnboarding)

		r.Get("/api/workspaces/{workspaceID}/items", h.ListWorkItems)
		r.Get("/api/workspaces/{workspaceID}/items/similar", h.ListSimilarItems)
		r.Get("/api/workspaces/{workspaceID}/items/{itemID}", h.GetWorkItem)
		r.Get("/api/workspaces/{workspaceID}/items/{itemID}/events", h.ListItemEvents)

		r.Get("/api/workspaces/{workspaceID}/questions", h.ListQuestions)
		r.Get("/api/workspaces/{workspaceID}/questions/similar", h.SimilarQuestions)
		r.Get("/api/workspaces/{workspaceID}/questions/{questionID}/comments", h.ListQuestionComments)
		r.Get("/api/workspaces/{workspaceID}/brief", h.GetBrief)
		r.Get("/api/workspaces/{workspaceID}/items/{itemID}/doc", h.GetDoc)
		r.Get("/api/workspaces/{workspaceID}/items/{itemID}/comments", h.ListItemComments)
		r.Get("/api/workspaces/{workspaceID}/meetings", h.ListMeetings)
		r.Get("/api/workspaces/{workspaceID}/standups", h.ListStandups)

		r.Get("/api/workspaces/{workspaceID}/items/{itemID}/gitlab", h.GetItemGitlabLinks)
		r.Get("/api/workspaces/{workspaceID}/time-logs", h.ListTimeLogs)
		r.Get("/api/workspaces/{workspaceID}/dashboard", h.GetDashboard)

		r.Get("/api/workspaces/{workspaceID}/releases", h.ListReleases)
		r.Get("/api/workspaces/{workspaceID}/releases/{releaseID}/notes", h.GetReleaseNotes)
		r.Get("/api/workspaces/{workspaceID}/sprints", h.ListSprints)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleViewer, StatusesLive...)
		r.Delete("/api/workspaces/{workspaceID}/members/{userID}", h.RemoveMember)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember, StatusesPlanning...)
		r.Post("/api/workspaces/{workspaceID}/tracks/{trackID}/members", h.JoinTrack)
		r.Post("/api/workspaces/{workspaceID}/tracks/{trackID}/members/{userID}/approve", h.ApproveTrackMember)
		r.Delete("/api/workspaces/{workspaceID}/tracks/{trackID}/members/{userID}", h.LeaveTrack)

		r.Post("/api/workspaces/{workspaceID}/items", h.CreateWorkItem)
		r.Patch("/api/workspaces/{workspaceID}/items/{itemID}", h.UpdateWorkItem)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/move", h.MoveWorkItem)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/archive", h.ArchiveWorkItem)
		r.Delete("/api/workspaces/{workspaceID}/items/{itemID}", h.DeleteWorkItem)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/transition", h.TransitionWorkItem)
		r.Put("/api/workspaces/{workspaceID}/items/{itemID}/assignees", h.SetAssignees)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/links", h.CreateItemLink)
		r.Delete("/api/workspaces/{workspaceID}/items/{itemID}/links/{toItemID}/{kind}", h.DeleteItemLink)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/triage", h.TriageBug)
		r.Post("/api/workspaces/{workspaceID}/meetings/{eventID}/action-items", h.ConvertActionItem)

		r.Put("/api/workspaces/{workspaceID}/items/{itemID}/release", h.SetItemRelease)
		r.With(idem).Post("/api/workspaces/{workspaceID}/items/{itemID}/ai/breakdown", h.SuggestTaskBreakdown)
		r.With(idem).Post("/api/workspaces/{workspaceID}/items/{itemID}/ai/assignees", h.SuggestAssignees)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember, StatusesNotFinal...)
		r.Put("/api/workspaces/{workspaceID}/onboarding/{stepID}/done", h.SetOnboardingStepDone)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember)
		r.Get("/api/workspaces/{workspaceID}/feedback", h.GetFeedback)
		r.Get("/api/workspaces/{workspaceID}/members/{userID}/report", h.GetMemberReport)
		r.Put("/api/workspaces/{workspaceID}/membership/showcase", h.SetShowcaseOptIn)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember, StatusesFeedback...)
		r.Post("/api/workspaces/{workspaceID}/feedback", h.SubmitPeerFeedback)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember, StatusesDiscuss...)
		r.Post("/api/workspaces/{workspaceID}/questions", h.AskQuestion)
		r.Post("/api/workspaces/{workspaceID}/questions/{questionID}/comments", h.CreateQuestionComment)
		r.Post("/api/workspaces/{workspaceID}/brief", h.CreateBriefPage)
		r.Post("/api/workspaces/{workspaceID}/brief/approve", h.ApproveBrief)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/doc/submit", h.SubmitDoc)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/doc/reviews", h.ReviewDoc)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/doc/design-review", h.ScheduleDesignReview)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/comments", h.CreateItemComment)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember, StatusesWork...)
		r.Put("/api/workspaces/{workspaceID}/standups", h.PostStandup)
		r.Post("/api/workspaces/{workspaceID}/items/{itemID}/time-logs", h.LogTime)
		r.Patch("/api/workspaces/{workspaceID}/time-logs/{logID}", h.UpdateTimeLog)
		r.Delete("/api/workspaces/{workspaceID}/time-logs/{logID}", h.DeleteTimeLog)

		r.Put("/api/workspaces/{workspaceID}/items/{itemID}/sprint", h.SetItemSprint)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleManager, StatusesWork...)
		r.Post("/api/workspaces/{workspaceID}/sprints", h.CreateSprint)
		r.Post("/api/workspaces/{workspaceID}/sprints/{sprintID}/start", h.StartSprint)
		r.Post("/api/workspaces/{workspaceID}/sprints/{sprintID}/close", h.CloseSprint)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleManager)
		r.Get("/api/workspaces/{workspaceID}/interests", h.ListInterests)

		r.With(idem).Post("/api/workspaces/{workspaceID}/items/{itemID}/ai/why-late", h.ExplainLate)
		r.With(idem).Post("/api/workspaces/{workspaceID}/ai/weekly-summary", h.GetWeeklySummary)
		r.Get("/api/workspaces/{workspaceID}/export/{kind}.csv", h.ExportCSV)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleManager, StatusesRecruit...)
		r.Patch("/api/workspaces/{workspaceID}/interests/{interestID}", h.ReviewInterest)
		r.Post("/api/workspaces/{workspaceID}/interests/{interestID}/rank", h.RankInterest)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleManager, StatusesPlanning...)
		r.Post("/api/workspaces/{workspaceID}/members", h.AddMember)
		r.Patch("/api/workspaces/{workspaceID}/members/{userID}", h.UpdateMember)
		r.Post("/api/workspaces/{workspaceID}/tracks", h.CreateTrack)
		r.Patch("/api/workspaces/{workspaceID}/tracks/{trackID}", h.UpdateTrack)
		r.Delete("/api/workspaces/{workspaceID}/tracks/{trackID}", h.DeleteTrack)
		r.Post("/api/workspaces/{workspaceID}/onboarding", h.CreateOnboardingStep)
		r.Patch("/api/workspaces/{workspaceID}/onboarding/{stepID}", h.UpdateOnboardingStep)
		r.Delete("/api/workspaces/{workspaceID}/onboarding/{stepID}", h.DeleteOnboardingStep)

		r.Post("/api/workspaces/{workspaceID}/releases", h.CreateRelease)
		r.Patch("/api/workspaces/{workspaceID}/releases/{releaseID}", h.UpdateRelease)
		r.With(idem).Post("/api/workspaces/{workspaceID}/ai/epics", h.SuggestEpics)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleManager, StatusesDiscuss...)
		r.Post("/api/workspaces/{workspaceID}/questions/{questionID}/answer", h.AnswerQuestion)
		r.With(idem).Post("/api/workspaces/{workspaceID}/requirement/gaps", h.RequirementGaps)
		r.Post("/api/workspaces/{workspaceID}/meetings", h.ScheduleMeeting)
		r.Put("/api/workspaces/{workspaceID}/meetings/{eventID}/attendance", h.RecordAttendance)

		r.With(idem).Post("/api/workspaces/{workspaceID}/items/{itemID}/ai/change-impact", h.ChangeImpact)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleOwner)
		r.Patch("/api/workspaces/{workspaceID}/status", h.SetProjectStatus)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleOwner, StatusesFeedback...)
		r.Post("/api/workspaces/{workspaceID}/certificates", h.IssueCertificate)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleOwner, StatusesNotFinal...)
		r.Patch("/api/workspaces/{workspaceID}", h.UpdateProject)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleOwner, StatusesLive...)
		r.Post("/api/workspaces/{workspaceID}/share-token", h.RotateShareToken)
		r.Post("/api/workspaces/{workspaceID}/transfer-owner", h.TransferOwner)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleOwner, StatusesPlanning...)
		r.Put("/api/workspaces/{workspaceID}/requirement", h.UpdateRequirement)

		r.Post("/api/workspaces/{workspaceID}/gitlab/provision", h.ProvisionGitlab)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleViewer)
		r.Get("/api/workspaces/{workspaceID}/gitlab/activity", h.GitActivity)
		r.Get("/api/workspaces/{workspaceID}/gitlab/contributions", h.GitContributions)
		r.Get("/api/workspaces/{workspaceID}/gitlab/ownership", h.GitOwnership)
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleMember)
		r.Get("/api/workspaces/{workspaceID}/checkpoints", h.GitCheckpoints)
		r.Get("/api/workspaces/{workspaceID}/checkpoints/{checkpointID}/proposals", h.ListProposals)
		r.Post("/api/workspaces/{workspaceID}/checkpoints/{checkpointID}/proposals", h.SubmitProposal)
		r.Post("/api/workspaces/{workspaceID}/proposals/{proposalID}/vote", h.VoteProposal())
		r.Delete("/api/workspaces/{workspaceID}/proposals/{proposalID}/vote", h.UnvoteProposal())
		r.Delete("/api/workspaces/{workspaceID}/proposals/{proposalID}", h.DeleteProposal())
	})

	r.Group(func(r chi.Router) {
		gate(r, RoleOwner, ProjectCompleted)
		r.Post("/api/workspaces/{workspaceID}/gitlab/handoff", h.GitHandoff)
	})
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/public/workspaces/{shareToken}", h.GetPublicProject)
	r.Post("/api/public/workspaces/{shareToken}/interest", h.SubmitInterest)
}
