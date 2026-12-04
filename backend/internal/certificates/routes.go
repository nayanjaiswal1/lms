package certificates

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
)

type Router struct {
	handler *Handler
	pool    *pgxpool.Pool
}

func New(pool *pgxpool.Pool, coursesRepo *courses.Repo, executor assessment.CodeExecutor, mentorAuth MentorAuthChecker, purchases PurchaseChecker) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, coursesRepo, executor, mentorAuth, purchases)
	return &Router{handler: newHandler(service, pool), pool: pool}
}

func (rt *Router) Service() *Service { return rt.handler.service }

const PermCertificates = "content.certificates"

const PermCoursesEdit = "courses.edit"

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	rt.handler.authzSvc = authzSvc
	r.With(authz.RequirePermission(authzSvc, PermCoursesEdit)).Group(func(r chi.Router) {
		r.Put("/api/courses/{courseID}/final-test", rt.handler.UpsertFinalTest)
		r.Get("/api/courses/{courseID}/certificate-threshold", rt.handler.GetCertificateThreshold)
		r.Put("/api/courses/{courseID}/certificate-threshold", rt.handler.UpsertCertificateThreshold)
		r.Post("/api/certificates/{id}/revoke", rt.handler.RevokeCertificate)
	})

	r.With(authz.RequireAnyPermission(authzSvc, PermCoursesEdit, "mentoring.view_students")).Group(func(r chi.Router) {
		r.Post("/api/courses/{courseID}/certificates/issue", rt.handler.IssueCertificate)
	})

	r.Get("/api/courses/{courseID}/final-test", rt.handler.GetFinalTest)

	r.With(authz.RequirePermission(authzSvc, PermCertificates)).Group(func(r chi.Router) {
		r.Post("/api/courses/{courseID}/final-test/attempt", rt.handler.SubmitAttempt)
		r.Get("/api/certificates/me", rt.handler.ListMyCertificates)
		r.Get("/api/courses/{courseID}/certificates/me", rt.handler.GetMyCertificateForCourse)
		r.Post("/api/courses/{courseID}/certificates", rt.handler.ClaimCertificate)
	})
}

func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/certificates/{uuid}", rt.handler.VerifyCertificate)
}
