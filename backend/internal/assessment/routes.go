package assessment

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/rewards"
)

func New(pool *pgxpool.Pool, cfg *config.Config, jobRegistry *jobs.Registry, rewardsSvc *rewards.Service, coursesSvc *courses.Service, groupsSvc *groups.Service, sandboxRuntime SandboxRuntime) *Handler {
	repo := NewRepo(pool)
	exec := NewExecutor(cfg)
	sandboxExec := NewSandboxExecutor(sandboxRuntime)
	service := NewService(repo, exec, sandboxExec, cfg)
	return NewHandler(repo, service, pool, jobRegistry, rewardsSvc, coursesSvc, groupsSvc)
}

const groupPath = "/api/groups/{" + groups.URLParamGroup + "}"

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	h.authzSvc = authzSvc
	need := func(code string) func(http.Handler) http.Handler { return authz.RequirePermission(authzSvc, code) }

	r.Group(func(r chi.Router) {
		r.Use(need("assessments.manage_questions"))

		r.Post("/api/categories", h.CreateCategory)
		r.Get("/api/categories", h.ListCategories)

		r.Post("/api/questions", h.CreateQuestion)
		r.Get("/api/questions", h.ListQuestions)
		r.Get("/api/questions/usage", h.ListQuestionUsage)
		r.Get("/api/questions/tags", h.ListQuestionTags)
		r.Get("/api/questions/{questionID}", h.GetQuestion)
		r.Patch("/api/questions/{questionID}", h.UpdateQuestion)
		r.Delete("/api/questions/{questionID}", h.ArchiveQuestion)
	})

	manager := h.groupsSvc.RequireAccess(groups.LevelManager)
	mentor := h.groupsSvc.RequireAccess(groups.LevelMentor)
	manageGroups := need(groups.PermManage)
	author := need(PermManageBatches)
	results := need("assessments.view_results")

	r.With(manageGroups, manager).Post(groupPath+"/invite", h.BulkInvite)
	r.With(manageGroups, manager).Get(groupPath+"/invitations", h.ListInvitations)
	r.With(manageGroups, manager).Delete(groupPath+"/invitations/{invID}", h.RevokeInvitation)
	r.With(manageGroups, manager).Post(groupPath+"/invitations/{invID}/resend", h.ResendInvitation)
	r.With(manageGroups, manager).Post(groupPath+"/import/parse", h.HandleImportParse)
	r.With(manageGroups, manager).Post(groupPath+"/import/validate", h.HandleImportValidate)
	r.With(manageGroups, manager, middleware.Idempotency(h.pool)).Post(groupPath+"/import/confirm", h.HandleImportConfirm)
	r.With(manageGroups, manager).Get(groupPath+"/import/report", h.HandleImportReport)

	r.With(author, mentor).Post(groupPath+"/courses", h.AssignGroupCourse)
	r.With(author, mentor).Delete(groupPath+"/courses/{courseID}", h.UnassignGroupCourse)
	r.With(author, mentor).Get(groupPath+"/courses", h.ListGroupCourses)
	r.With(author, mentor).Post(groupPath+"/offline-tests", h.CreateOfflineTestScores)
	r.With(author, mentor).Patch(groupPath+"/offline-tests/{testID}/scores/{userID}", h.UpdateOfflineTestScore)

	r.With(results, mentor).Get(groupPath+"/progress", h.GetGroupProgress)
	r.With(results, mentor).Get(groupPath+"/analytics", h.GetGroupAnalytics)
	r.With(results, mentor).Get(groupPath+"/offline-tests", h.ListOfflineTests)
	r.With(results, mentor).Get(groupPath+"/offline-tests/{testID}", h.GetOfflineTest)

	r.With(author).Post("/api/test-templates", h.CreateTestTemplate)
	r.With(author).Get("/api/test-templates", h.ListTestTemplates)

	r.With(need("assessments.create")).Post("/api/assessments", h.CreateAssessment)
	r.With(need("assessments.publish")).Post("/api/assessments/{assessmentID}/status", h.SetAssessmentStatus)

	r.With(authz.RequireAnyPermission(authzSvc, "assessments.create", "assessments.edit")).Get("/api/assessments", h.ListAssessments)
	r.With(authz.RequireAnyPermission(authzSvc, "assessments.create", "assessments.edit")).Get("/api/assessments/{assessmentID}", h.GetAssessment)
	r.Group(func(r chi.Router) {
		r.Use(need("assessments.edit"))

		r.Patch("/api/assessments/{assessmentID}", h.UpdateAssessment)
		r.Post("/api/assessments/{assessmentID}/questions", h.AddAssessmentQuestion)
		r.Post("/api/assessments/{assessmentID}/questions/auto-select", h.AutoSelectAssessmentQuestions)
		r.Delete("/api/assessments/{assessmentID}/questions/{aqID}", h.RemoveAssessmentQuestion)

		r.Post("/api/assessments/{assessmentID}/assignments", h.CreateAssignment)
		r.Get("/api/assessments/{assessmentID}/assignments", h.ListAssignments)
		r.Delete("/api/assessments/{assessmentID}/assignments/{assignmentID}", h.DeleteAssignment)

		r.Patch("/api/assessments/{assessmentID}/candidates/{candidateID}/override", h.OverridePublicCandidateScore)
		r.Patch("/api/attempts/{attemptID}/answers/{answerID}/override", h.OverrideAnswerScore)
	})

	r.Group(func(r chi.Router) {
		r.Use(need("assessments.view_results"))

		assessmentScope := mentorAssessmentScope(h.pool, h.groupsSvc)
		r.With(assessmentScope).Get("/api/assessments/{assessmentID}/analytics", h.AssessmentAnalytics)
		r.With(assessmentScope).Get("/api/assessments/{assessmentID}/attempts", h.ListAssessmentAttempts)
		r.With(assessmentScope).Get("/api/assessments/{assessmentID}/candidates", h.GetPublicCandidates)
		r.With(mentorAttemptScope(h.pool, h.groupsSvc)).Get("/api/attempts/{attemptID}/proctoring", h.AttemptProctoringLog)
		r.Get("/api/analytics/overview", h.OrgAnalytics)

		r.Get("/api/interview/review-queue", h.HandleReviewQueue)

		r.Get("/api/assessments/grading-queue", h.GetGradingQueue)
	})

	r.Group(func(r chi.Router) {
		r.Get("/api/my/assessments", h.ListMyAssessments)
		r.Get("/api/my/analytics", h.MyAnalytics)
		r.Get("/api/my/assessment-results", h.ListMyResults)
		r.Get("/api/my/assessments/{assessmentID}/attempts", h.ListMyAssessmentAttempts)

		r.Post("/api/invitations/accept", h.AcceptInvitation)
		r.Post("/api/invitations/decline", h.DeclineInvitation)

		r.Post("/api/assessments/{assessmentID}/attempts", h.StartAttempt)
		r.Get("/api/attempts/{attemptID}", h.ResumeAttempt)
		r.Put("/api/attempts/{attemptID}/answers", h.SaveAnswer)
		r.Put("/api/attempts/{attemptID}/marks", h.SaveMarks)
		r.Post("/api/attempts/{attemptID}/questions/{assessmentQuestionID}/run", h.RunCode)
		r.Post("/api/attempts/{attemptID}/events", h.RecordEvent)
		r.Post("/api/attempts/{attemptID}/submit", h.SubmitAttempt)
		r.Get("/api/attempts/{attemptID}/result", h.GetAttemptResult)

		r.Get("/api/attempts/{attemptID}/evaluation/status", h.HandleGetEvaluationStatus)
		r.Get("/api/attempts/{attemptID}/evaluation", h.HandleGetEvaluation)
		r.Get("/api/attempts/{attemptID}/compare/{otherID}", h.HandleCompareEvaluations)
		r.Get("/api/interview/progress", h.HandleStudentProgress)
		r.Get("/api/interview/skills", h.HandleSkillTrends)
	})
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/invitations/preview/{token}", h.PreviewInvitation)

	r.Get("/api/p/{code}", h.GetPublicTest)
	r.Post("/api/p/{code}/start", h.StartPublicAttempt)
	r.Post("/api/p/{code}/submit", h.SubmitPublicAttempt)
	r.Get("/api/p/{code}/result", h.GetPublicResult)
}
