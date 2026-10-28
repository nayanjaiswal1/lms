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

// New builds the fully-wired assessment handler from the shared pool, config, and jobs registry.
// jobRegistry is used by SubmitAttempt to enqueue eval.subjective jobs via the Job Management System.
// coursesSvc lets a passed assessment complete the course module that embeds it.
// groupsSvc resolves group access and mentor scoping for every group-scoped route and results query.
// sandboxRuntime is the same labs.ContainerRuntime the labs domain uses (Docker or
// Kubernetes, chosen once at startup — see internal/api/router.go); it grades
// "sandbox" runtime coding questions (real FastAPI/React execution) by running
// them in the same container infrastructure labs already uses. May be nil in
// deploys with no container runtime configured — sandbox questions then grade
// as pending manual review, same as an unconfigured Piston/Judge0 executor.
func New(pool *pgxpool.Pool, cfg *config.Config, jobRegistry *jobs.Registry, rewardsSvc *rewards.Service, coursesSvc *courses.Service, groupsSvc *groups.Service, sandboxRuntime SandboxRuntime) *Handler {
	repo := NewRepo(pool)
	exec := NewExecutor(cfg)
	sandboxExec := NewSandboxExecutor(sandboxRuntime)
	service := NewService(repo, exec, sandboxExec, cfg)
	return NewHandler(repo, service, pool, jobRegistry, rewardsSvc, coursesSvc, groupsSvc)
}

// groupPath is the URL prefix of every group-scoped module route.
const groupPath = "/api/groups/{" + groups.URLParamGroup + "}"

// RegisterRoutes mounts the assessment API onto the given router. The caller is
// responsible for applying RequireAuth + RequireCSRF before this; here we add
// per-group permission guards on top.
//
// Authoring groups — assessments.manage_questions (categories, question bank),
// assessments.manage_batches (group courses, offline test scores and
// templates), groups.manage (bulk invite/import),
// assessments.create/edit/publish (assessment lifecycle, assignments, grading
// overrides). The seeded mentor role holds none of these.
// Results group — assessments.view_results: read-only results, progress, and
// analytics views; callers without groups.manage are scoped to the groups
// they mentor (and their descendants).
// Student group — any authenticated org member: take tests, view own results.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	h.authzSvc = authzSvc
	need := func(code string) func(http.Handler) http.Handler { return authz.RequirePermission(authzSvc, code) }

	// ─── Question bank (assessments.manage_questions) ─────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(need("assessments.manage_questions"))

		// Question categories
		r.Post("/api/categories", h.CreateCategory)
		r.Get("/api/categories", h.ListCategories)

		// Question bank
		r.Post("/api/questions", h.CreateQuestion)
		r.Get("/api/questions", h.ListQuestions)
		r.Get("/api/questions/usage", h.ListQuestionUsage)
		r.Get("/api/questions/tags", h.ListQuestionTags)
		r.Get("/api/questions/{questionID}", h.GetQuestion)
		r.Patch("/api/questions/{questionID}", h.UpdateQuestion)
		r.Delete("/api/questions/{questionID}", h.ArchiveQuestion)
	})

	// ─── Group modules ────────────────────────────────────────────────────────
	// Group-scoped routes are registered with flat /api/groups/{groupID}/… paths
	// (never r.Route/Mount on that prefix: chi would panic against the core
	// groups routes). Every one carries a RequireAccess guard on top of its
	// permission code.
	manager := h.groupsSvc.RequireAccess(groups.LevelManager)
	mentor := h.groupsSvc.RequireAccess(groups.LevelMentor)
	manageGroups := need(groups.PermManage)
	author := need(PermManageBatches)
	results := need("assessments.view_results")

	// Invitations and bulk import (groups.manage + manager access).
	r.With(manageGroups, manager).Post(groupPath+"/invite", h.BulkInvite)
	r.With(manageGroups, manager).Get(groupPath+"/invitations", h.ListInvitations)
	r.With(manageGroups, manager).Delete(groupPath+"/invitations/{invID}", h.RevokeInvitation)
	r.With(manageGroups, manager).Post(groupPath+"/invitations/{invID}/resend", h.ResendInvitation)
	r.With(manageGroups, manager).Post(groupPath+"/import/parse", h.HandleImportParse)
	r.With(manageGroups, manager).Post(groupPath+"/import/validate", h.HandleImportValidate)
	r.With(manageGroups, manager, middleware.Idempotency(h.pool)).Post(groupPath+"/import/confirm", h.HandleImportConfirm)
	r.With(manageGroups, manager).Get(groupPath+"/import/report", h.HandleImportReport)

	// Courses and offline-test scores: authoring (assessments.manage_batches) on a group the caller mentors.
	r.With(author, mentor).Post(groupPath+"/courses", h.AssignGroupCourse)
	r.With(author, mentor).Delete(groupPath+"/courses/{courseID}", h.UnassignGroupCourse)
	r.With(author, mentor).Get(groupPath+"/courses", h.ListGroupCourses)
	r.With(author, mentor).Post(groupPath+"/offline-tests", h.CreateOfflineTestScores)
	r.With(author, mentor).Patch(groupPath+"/offline-tests/{testID}/scores/{userID}", h.UpdateOfflineTestScore)

	// Progress, analytics and offline-test results (assessments.view_results).
	r.With(results, mentor).Get(groupPath+"/progress", h.GetGroupProgress)
	r.With(results, mentor).Get(groupPath+"/analytics", h.GetGroupAnalytics)
	r.With(results, mentor).Get(groupPath+"/offline-tests", h.ListOfflineTests)
	r.With(results, mentor).Get(groupPath+"/offline-tests/{testID}", h.GetOfflineTest)

	// Offline test templates — reusable name + default max score
	r.With(author).Post("/api/test-templates", h.CreateTestTemplate)
	r.With(author).Get("/api/test-templates", h.ListTestTemplates)

	// ─── Assessment lifecycle (assessments.create / edit / publish) ───────────
	r.With(need("assessments.create")).Post("/api/assessments", h.CreateAssessment)
	r.With(need("assessments.publish")).Post("/api/assessments/{assessmentID}/status", h.SetAssessmentStatus)
	// Authors who can create assessments must be able to list and open them, even without edit.
	r.With(authz.RequireAnyPermission(authzSvc, "assessments.create", "assessments.edit")).Get("/api/assessments", h.ListAssessments)
	r.With(authz.RequireAnyPermission(authzSvc, "assessments.create", "assessments.edit")).Get("/api/assessments/{assessmentID}", h.GetAssessment)
	r.Group(func(r chi.Router) {
		r.Use(need("assessments.edit"))

		// GET routes here return assessment definitions (incl. question/answer
		// content), which view_results (results, not definitions) doesn't cover.
		r.Patch("/api/assessments/{assessmentID}", h.UpdateAssessment)
		r.Post("/api/assessments/{assessmentID}/questions", h.AddAssessmentQuestion)
		r.Post("/api/assessments/{assessmentID}/questions/auto-select", h.AutoSelectAssessmentQuestions)
		r.Delete("/api/assessments/{assessmentID}/questions/{aqID}", h.RemoveAssessmentQuestion)

		// Assignment (who takes the assessment) — authoring, not results review
		r.Post("/api/assessments/{assessmentID}/assignments", h.CreateAssignment)
		r.Get("/api/assessments/{assessmentID}/assignments", h.ListAssignments)
		r.Delete("/api/assessments/{assessmentID}/assignments/{assignmentID}", h.DeleteAssignment)

		// Grading-outcome overrides — mutate a score/answer verdict, not a view.
		r.Patch("/api/assessments/{assessmentID}/candidates/{candidateID}/override", h.OverridePublicCandidateScore)
		r.Patch("/api/attempts/{attemptID}/answers/{answerID}/override", h.OverrideAnswerScore)
	})

	// ─── Results: read/view + mentoring-roster management ─────────────────────
	r.Group(func(r chi.Router) {
		r.Use(need("assessments.view_results"))
		// Analytics + results review (view-only)
		assessmentScope := mentorAssessmentScope(h.pool, h.groupsSvc)
		r.With(assessmentScope).Get("/api/assessments/{assessmentID}/analytics", h.AssessmentAnalytics)
		r.With(assessmentScope).Get("/api/assessments/{assessmentID}/attempts", h.ListAssessmentAttempts)
		r.With(assessmentScope).Get("/api/assessments/{assessmentID}/candidates", h.GetPublicCandidates)
		r.With(mentorAttemptScope(h.pool, h.groupsSvc)).Get("/api/attempts/{attemptID}/proctoring", h.AttemptProctoringLog)
		r.Get("/api/analytics/overview", h.OrgAnalytics)

		// Interview evaluation — staff review queue (mentor-scoped inside the handler)
		r.Get("/api/interview/review-queue", h.HandleReviewQueue)

		// Dashboard: attempts with answers still awaiting a staff grade
		// (mentor-scoped inside the handler).
		r.Get("/api/assessments/grading-queue", h.GetGradingQueue)
	})

	// ─── Student: take tests ──────────────────────────────────────────────────
	r.Group(func(r chi.Router) {
		r.Get("/api/my/assessments", h.ListMyAssessments)
		r.Get("/api/my/analytics", h.MyAnalytics)

		// Invitation accept/decline — any authenticated user (students accepting
		// group invitations must reach this endpoint before they are org members).
		r.Post("/api/invitations/accept", h.AcceptInvitation)
		r.Post("/api/invitations/decline", h.DeclineInvitation)

		r.Post("/api/assessments/{assessmentID}/attempts", h.StartAttempt)
		r.Get("/api/attempts/{attemptID}", h.ResumeAttempt)
		r.Put("/api/attempts/{attemptID}/answers", h.SaveAnswer)
		r.Post("/api/attempts/{attemptID}/questions/{assessmentQuestionID}/run", h.RunCode)
		r.Post("/api/attempts/{attemptID}/events", h.RecordEvent)
		r.Post("/api/attempts/{attemptID}/submit", h.SubmitAttempt)
		r.Get("/api/attempts/{attemptID}/result", h.GetAttemptResult)

		// Interview evaluation — students poll for their own eval status and results
		r.Get("/api/attempts/{attemptID}/evaluation/status", h.HandleGetEvaluationStatus)
		r.Get("/api/attempts/{attemptID}/evaluation", h.HandleGetEvaluation)
		r.Get("/api/attempts/{attemptID}/compare/{otherID}", h.HandleCompareEvaluations)
		r.Get("/api/interview/progress", h.HandleStudentProgress)
		r.Get("/api/interview/skills", h.HandleSkillTrends)
	})
}

// RegisterPublicRoutes mounts routes that do not require authentication.
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/invitations/preview/{token}", h.PreviewInvitation)

	// Hiring / public assessment routes — no auth, keyed by short_code.
	r.Get("/api/p/{code}", h.GetPublicTest)
	r.Post("/api/p/{code}/start", h.StartPublicAttempt)
	r.Post("/api/p/{code}/submit", h.SubmitPublicAttempt)
	r.Get("/api/p/{code}/result", h.GetPublicResult)
}
