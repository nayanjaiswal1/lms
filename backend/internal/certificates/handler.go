package certificates

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service  *Service
	pool     *pgxpool.Pool
	authzSvc *authz.Service
}

func newHandler(service *Service, pool *pgxpool.Pool) *Handler {
	return &Handler{service: service, pool: pool}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:            {Status: http.StatusNotFound, Message: "Not found."},
	ErrCourseNotFound:      {Status: http.StatusNotFound, Message: "Not found."},
	ErrAlreadyRevoked:      {Status: http.StatusConflict, Message: "This certificate is already revoked."},
	ErrNoFinalTest:         {Status: http.StatusNotFound, Message: "Not found."},
	ErrNotEnrolled:         {Status: http.StatusForbidden, Message: "You are not enrolled in this course."},
	ErrNotAssignedMentor:   {Status: http.StatusForbidden, Message: "You are not this student's assigned mentor."},
	ErrCourseNotComplete:   {Status: http.StatusUnprocessableEntity, Message: "Complete every module in this course before taking the final test."},
	ErrAttemptsExhausted:   {Status: http.StatusUnprocessableEntity, Message: "You have used all of your attempts for this final test."},
	ErrInvalidQuestions:    {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"questions": "must have at least one question"}},
	ErrInvalidTimeLimit:    {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"time_limit_minutes": "must be positive"}},
	ErrInvalidPassingScore: {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"passing_score_percent": "must be between 1 and 100"}},
	ErrInvalidMaxAttempts:  {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"max_attempts": "must be positive"}},
	ErrInvalidThreshold:    {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"threshold_percent": "must be between 1 and 100"}},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

func (h *Handler) UpsertFinalTest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req UpsertFinalTestRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	ft, err := h.service.UpsertFinalTest(r.Context(), claims.OrgID, courseID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ft)
}

func (h *Handler) GetFinalTest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	canEdit, err := h.authzSvc.HasPermission(r.Context(), claims.UserID, claims.OrgID, PermCoursesEdit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	if canEdit {
		ft, err := h.service.GetFinalTestForEdit(r.Context(), claims.OrgID, courseID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, ft)
		return
	}
	allowed, err := h.authzSvc.HasPermission(r.Context(), claims.UserID, claims.OrgID, PermCertificates)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "You do not have permission to do that.")
		return
	}
	ft, err := h.service.GetFinalTestForStudent(r.Context(), claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ft)
}

func (h *Handler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req SubmitAttemptRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	resp, err := h.service.SubmitAttempt(r.Context(), claims.OrgID, claims.UserID, courseID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

func (h *Handler) ListMyCertificates(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	certs, err := h.service.ListMyCertificates(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, certs)
}

func (h *Handler) GetMyCertificateForCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	cert, err := h.service.GetMyCertificateForCourse(r.Context(), claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cert)
}

func (h *Handler) VerifyCertificate(w http.ResponseWriter, r *http.Request) {
	certUUID := chi.URLParam(r, "uuid")
	cert, err := h.service.VerifyCertificate(r.Context(), certUUID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	status, code := StatusValid, http.StatusOK
	if cert.RevokedAt != nil {
		status, code = StatusRevoked, http.StatusGone
	}
	httputil.WriteJSON(w, code, PublicCertificate{
		CertUUID:    cert.CertUUID,
		CourseTitle: cert.CourseTitle,
		LearnerName: cert.LearnerName,
		IssuedAt:    cert.IssuedAt,
		IssueType:   cert.IssueType,
		Status:      status,
		RevokedAt:   cert.RevokedAt,
	})
}

func (h *Handler) RevokeCertificate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req RevokeCertificateRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if n := utf8.RuneCountInString(reason); n < 1 || n > 500 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reason": "must be 1 to 500 characters"})
		return
	}
	certID := chi.URLParam(r, "id")
	if _, err := uuid.Parse(certID); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
		return
	}
	if err := h.service.repo.Revoke(r.Context(), claims.OrgID, certID, claims.UserID, reason); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) IssueCertificate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req IssueCertificateRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.StudentID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"student_id": "required"})
		return
	}
	courseID := chi.URLParam(r, "courseID")

	unscoped, err := h.authzSvc.HasPermission(r.Context(), claims.UserID, claims.OrgID, PermCoursesEdit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	cert, err := h.service.IssueByMentor(r.Context(), claims.OrgID, claims.UserID, unscoped, req.StudentID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, cert)
}

func (h *Handler) ClaimCertificate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	cert, err := h.service.CheckThresholdIssue(r.Context(), claims.OrgID, claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cert)
}

func (h *Handler) UpsertCertificateThreshold(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req UpsertCertificateRuleRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	err := h.service.UpsertCertificateThreshold(r.Context(), claims.OrgID, courseID, &req.ThresholdPercent)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"threshold_percent": req.ThresholdPercent})
}

func (h *Handler) GetCertificateThreshold(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	threshold, err := h.service.GetCertificateThreshold(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"threshold_percent": threshold})
}
