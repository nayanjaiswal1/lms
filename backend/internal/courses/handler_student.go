package courses

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/ratelimit"
)

// clientCompletableModuleTypes are module types whose "completed" status may
// be set directly by the student's client. Lab and assessment modules are
// deliberately excluded — those only complete via server-verified events
// (lab.Service.VerifyTask, assessment.Service.Submit) that call
// Service.CompleteModule themselves, so a client can never PATCH its way to
// finishing a lab or assessment without actually doing it.
var clientCompletableModuleTypes = map[string]bool{
	ModuleTypeVideo:        true,
	ModuleTypePDF:          true,
	ModuleTypeNotes:        true,
	ModuleTypeSystemDesign: true,
}

// GetModuleContent serves module content to enrolled students (or free-preview viewers).
func (h *Handler) GetModuleContent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	mc, err := h.service.GetModuleContent(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, mc)
}

// Enroll enrolls the authenticated student in a free course.
func (h *Handler) Enroll(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	course, err := h.repo.GetCourse(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if course.Status != StatusPublished {
		httputil.WriteError(w, http.StatusNotFound, "Course not found.")
		return
	}
	if !course.IsFree {
		httputil.WriteError(w, http.StatusPaymentRequired, "This course requires payment.")
		return
	}
	userID := claims.UserID
	e := Enrollment{UserID: userID, CourseID: courseID, EnrolledBy: &userID}
	created, err := h.repo.CreateEnrollment(r.Context(), e)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	h.recordAudit(r, claims.OrgID, userID, "course.enrolled", "course", courseID)
	httputil.WriteJSON(w, http.StatusCreated, created)
}

// StartCheckout begins a paid-course purchase: validates the course and any
// coupon code, opens a checkout with the requested (or default) payments
// provider, and returns what the frontend needs to send the student to
// finish paying. It does NOT grant access — only a webhook-confirmed
// purchase (see PurchaseStatus) does, since a real gateway confirms
// asynchronously and the request/response here only starts that process.
// Free courses must go through Enroll instead — that endpoint stays
// 402-blocked for paid courses, and this one is 400-blocked for free
// courses, so each course only ever has one valid path to access.
func (h *Handler) StartCheckout(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	course, err := h.repo.GetCourse(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if course.IsFree || course.PriceCents <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "This course is free — use /enroll instead.")
		return
	}
	var req struct {
		Provider   string `json:"provider"`
		CouponCode string `json:"coupon_code"`
	}
	if r.ContentLength != 0 && !httputil.DecodeJSON(w, r, &req) {
		return
	}
	// Checkout is a coupon oracle too — it answers "is this code real?" just
	// as PreviewCoupon does, so it shares the same per-user attempt budget.
	if req.CouponCode != "" && h.limitCouponAttempts(w, r, claims.UserID) {
		return
	}

	session, err := h.purchaser.StartCheckout(r.Context(), CheckoutRequest{
		OrgID: claims.OrgID, UserID: claims.UserID, CourseID: courseID,
		Provider: req.Provider, CouponCode: req.CouponCode,
	})
	if err != nil {
		var ce conflictError
		if errors.As(err, &ce) && ce.IsConflict() {
			httputil.WriteError(w, http.StatusConflict, "You have already purchased this course.")
			return
		}
		if errors.Is(err, payments.ErrUnknownProvider) {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Unknown payment provider.")
			return
		}
		// A coupon rejected at checkout-start is the client's problem to fix,
		// not a server fault — the code may have expired, been exhausted, or
		// been redeemed by this student between preview and purchase.
		if writeCouponError(w, err) {
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, session)
}

// limitCouponAttempts enforces a per-user budget on coupon-code guesses and
// reports whether the caller should stop. Keyed on the user, not the client
// IP: every browser-facing call reaches this service from the Next.js server,
// so an IP-keyed limit would let one attacker exhaust the budget for the
// entire user base while never singling themselves out (the same reasoning
// behind auth.Handler.limitByAccount).
func (h *Handler) limitCouponAttempts(w http.ResponseWriter, r *http.Request, userID string) bool {
	return h.allowOrReject(w, r, "coupon", userID, h.cfg.CouponRateLimitMax, h.cfg.CouponRateLimitWindow,
		"Too many coupon attempts. Please try again later.")
}

// allowOrReject spends one unit of the user's budget in bucket and, when it is
// exhausted, writes the 429 + Retry-After and returns true.
func (h *Handler) allowOrReject(w http.ResponseWriter, r *http.Request, bucket, userID string, max int, window time.Duration, msg string) bool {
	allowed, retryAfter := h.limiter.Allow(r.Context(), "rl:"+bucket+":"+userID, max, window)
	if allowed {
		return false
	}
	w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retryAfter)))
	httputil.WriteError(w, http.StatusTooManyRequests, msg)
	return true
}

// userRateLimit is middleware applying a per-user budget to a route group.
func (h *Handler) userRateLimit(bucket string, max int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.RequireClaims(w, r)
			if !ok {
				return
			}
			if h.allowOrReject(w, r, bucket, claims.UserID, max, window, "Too many requests. Please try again later.") {
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// writeCouponError maps the coupons package's sentinel errors to their HTTP
// response and reports whether it recognized err — shared by PreviewCoupon
// and StartCheckout so the two can never disagree about what "this coupon is
// expired" looks like to a client.
func writeCouponError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, coupons.ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Invalid coupon code.")
	case errors.Is(err, coupons.ErrExpired):
		httputil.WriteError(w, http.StatusUnprocessableEntity, "This coupon is expired or not yet active.")
	case errors.Is(err, coupons.ErrExhausted):
		httputil.WriteError(w, http.StatusUnprocessableEntity, "This coupon has reached its redemption limit.")
	case errors.Is(err, coupons.ErrAlreadyUsed):
		httputil.WriteError(w, http.StatusUnprocessableEntity, "You've already used this coupon.")
	default:
		return false
	}
	return true
}

// PurchaseStatus is polled by the frontend's checkout return page after a
// gateway redirect (or Checkout.js modal close) — the redirect itself never
// grants access, only a webhook-confirmed "completed" status does, which may
// arrive slightly after the redirect.
func (h *Handler) PurchaseStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	status, err := h.purchaser.PurchaseStatus(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "courseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, status)
}

// GetReceipt returns a completed purchase's receipt — the caller's own
// purchase only (see mentoring.Service.GetReceipt), regardless of course.
func (h *Handler) GetReceipt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	receipt, err := h.purchaser.GetReceipt(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "purchaseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, receipt)
}

// RefundPurchase reverses a completed purchase via the gateway and revokes
// the enrollment it granted. Staff-only — gated by payments.manage_refunds
// in routes.go; never self-serve, so a human always reviews the request
// before money moves.
func (h *Handler) RefundPurchase(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.purchaser.Refund(r.Context(), claims.OrgID, httputil.URLParam(r, "purchaseID")); err != nil {
		var ce refundClientError
		if errors.As(err, &ce) && ce.IsClientError() {
			httputil.WriteError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Purchase refunded."})
}

// PreviewCoupon validates a coupon code against a paid course and returns the
// discount it would apply — advisory only, re-validated and recomputed
// server-side again at webhook confirmation, so a client can never trust
// (or forge) the discount shown here into a lower actual charge.
func (h *Handler) PreviewCoupon(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	course, err := h.repo.GetCourse(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if course.IsFree || course.PriceCents <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "This course is free — no coupon needed.")
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if h.limitCouponAttempts(w, r, claims.UserID) {
		return
	}
	preview, err := h.coupons.Preview(r.Context(), claims.OrgID, claims.UserID, courseID, req.Code, course.PriceCents)
	if err != nil {
		if !writeCouponError(w, err) {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not apply coupon.")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, preview)
}

// MyEnrollments returns a page of the courses the authenticated student is enrolled in.
func (h *Handler) MyEnrollments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.repo.GetMyEnrollments(r.Context(), claims.UserID, claims.OrgID, r.URL.Query().Get("archived") == "true", p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// ArchiveEnrollment hides or restores the caller's enrollment in My Courses; access and progress stay.
func (h *Handler) ArchiveEnrollment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Archived bool `json:"archived"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.repo.SetEnrollmentArchived(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "courseID"), req.Archived); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Unenroll leaves a free course and deletes the caller's progress in it; a paid or group-assigned
// enrollment is rejected with 409.
func (h *Handler) Unenroll(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	if err := h.repo.Unenroll(r.Context(), claims.OrgID, claims.UserID, courseID); err != nil {
		writeDomainError(w, err)
		return
	}
	h.recordAudit(r, claims.OrgID, claims.UserID, "course.unenrolled", "course", courseID)
	w.WriteHeader(http.StatusNoContent)
}

// UpdateProgress updates module progress for the authenticated student.
// When a video/pdf/notes module is marked completed, XP is awarded and streak
// is updated; if that finishes the entire course, course-completion XP fires
// too. Lab and assessment modules reject a client-submitted "completed" status
// — those only complete through server-verified events (see
// clientCompletableModuleTypes).
func (h *Handler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Status              string `json:"status"`
		LastPositionSeconds int    `json:"last_position_seconds"`
		// SkipChecks is the learner's own "hide knowledge checks" preference
		// (client-side setting) — it only ever relaxes their own gate.
		SkipChecks bool `json:"skip_checks"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	validStatuses := map[string]bool{ProgressNotStarted: true, ProgressInProgress: true, ProgressCompleted: true}
	if !validStatuses[req.Status] {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Invalid status."})
		return
	}
	moduleID := httputil.URLParam(r, "moduleID")
	m, err := h.service.CheckModuleAccess(r.Context(), claims.OrgID, claims.UserID, moduleID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if req.Status == ProgressCompleted {
		// A notes lesson carrying a required lab completes through the lab
		// (finalizeTaskPass), never by a direct client call.
		if m.LabID != nil && m.LabIsRequired {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
				"status": "Finish the lab to complete this module.",
			})
			return
		}
		if !clientCompletableModuleTypes[m.Type] {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
				"status": "This module completes automatically once you finish it.",
			})
			return
		}
		// A notes module authored with an embedded ```knowledge-check block
		// (see contentpipeline/generator/render_lesson.go) can't be marked
		// complete until every required question has a recorded correct
		// attempt — checked server-side (not just the UI button's disabled
		// state) so a direct API call can't skip the questions, same
		// rationale as the clientCompletableModuleTypes check above.
		if len(m.KnowledgeCheck) > 0 {
			passed, err := h.repo.GetPassedQuestionIDs(r.Context(), claims.UserID, moduleID)
			if err != nil {
				writeDomainError(w, err)
				return
			}
			passedSet := make(map[string]bool, len(passed))
			for _, id := range passed {
				passedSet[id] = true
			}
			for _, q := range m.KnowledgeCheck {
				if !passedSet[q.ID] {
					httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
						"status": "Answer the knowledge check correctly first.",
					})
					return
				}
			}
		}
		updated, rewardResult, err := h.service.CompleteModule(r.Context(), claims.UserID, claims.OrgID, moduleID, m.CourseID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"progress": updated, "rewards": rewardResult})
		return
	}

	updated, err := h.repo.UpsertProgress(r.Context(), ModuleProgress{
		UserID:              claims.UserID,
		ModuleID:            moduleID,
		CourseID:            m.CourseID,
		Status:              req.Status,
		LastPositionSeconds: req.LastPositionSeconds,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"progress": updated})
}

// GetMyProgress returns the authenticated student's aggregate and per-module
// progress in a course.
func (h *Handler) GetMyProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	cp, err := h.repo.GetCourseProgress(r.Context(), claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	modules, err := h.repo.GetModuleProgressForCourse(r.Context(), claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, CourseProgressSummary{
		Completed: cp.Completed,
		Total:     cp.Total,
		Pct:       cp.Pct,
		Modules:   modules,
	})
}

// RecordCheckAttempt records one submit of an embedded lesson knowledge-check
// question (right or wrong — every attempt is kept for future analytics).
// MCQ answers are graded here, server-side, against the module's stored
// answer key, so a client can't fake a pass. "sql" questions have no
// server-side executor (see backend/internal/assessment/executor.go, which
// has no "sql" language entry either) — ClientCorrect is trusted only for
// that type, the same trust level the pre-existing sql-challenge lesson
// segment already ships for SQL grading.
func (h *Handler) RecordCheckAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		QuestionID    string          `json:"question_id"`
		Answer        json.RawMessage `json:"answer"`
		ClientCorrect bool            `json:"client_correct"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	moduleID := httputil.URLParam(r, "moduleID")
	m, err := h.repo.GetModule(r.Context(), claims.OrgID, moduleID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	var spec *KnowledgeCheckQuestion
	for i := range m.KnowledgeCheck {
		if m.KnowledgeCheck[i].ID == req.QuestionID {
			spec = &m.KnowledgeCheck[i]
			break
		}
	}
	if spec == nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"question_id": "Unknown knowledge-check question."})
		return
	}

	var isCorrect bool
	switch spec.Type {
	case "mcq":
		var a struct {
			Selected string `json:"selected"`
		}
		if err := json.Unmarshal(req.Answer, &a); err != nil {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"answer": "Invalid answer."})
			return
		}
		isCorrect = a.Selected != "" && a.Selected == spec.Correct
	case "sql":
		isCorrect = req.ClientCorrect
	default:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"question_type": "Unsupported question type."})
		return
	}

	attempt, err := h.repo.InsertCheckAttempt(r.Context(), LessonCheckAttempt{
		OrgID:        claims.OrgID,
		UserID:       claims.UserID,
		ModuleID:     moduleID,
		QuestionID:   req.QuestionID,
		QuestionType: spec.Type,
		Answer:       req.Answer,
		IsCorrect:    isCorrect,
	}, *spec)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	resp := checkAttemptResponse{LessonCheckAttempt: attempt}
	if attempt.IsCorrect && m.ContentBody != nil {
		resp.Explanation = knowledgeCheckExplanation(*m.ContentBody, req.QuestionID)
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

// checkAttemptResponse is a recorded attempt plus, once it is correct, the
// question's explanation (withheld from the lesson body until then).
type checkAttemptResponse struct {
	LessonCheckAttempt
	Explanation string `json:"explanation,omitempty"`
}

// GetMyCheckProgress returns the knowledge-check question IDs the
// authenticated student has ever answered correctly for a module — used to
// seed the frontend's Mark-Complete gate on page load without re-asking
// already-passed questions.
func (h *Handler) GetMyCheckProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ids, err := h.repo.GetPassedQuestionIDs(r.Context(), claims.UserID, httputil.URLParam(r, "moduleID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"passed_question_ids": ids})
}

// GetNextTopic serves the "what to learn next" card: the course the student
// should pick up next, by rule (see Service.GetNextTopic). The optional `skip`
// query param is a comma-separated list of course ids already shown.
func (h *Handler) GetNextTopic(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var skip []string
	if raw := r.URL.Query().Get("skip"); raw != "" {
		skip = strings.Split(raw, ",")
	}
	topic, err := h.service.GetNextTopic(r.Context(), claims.OrgID, claims.UserID, skip)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, topic)
}

// GetAllProgress returns all student progress for a course (instructor/mentor view).
func (h *Handler) GetAllProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rows, err := h.repo.GetAllStudentProgress(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"progress": rows})
}
