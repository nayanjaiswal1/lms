package courses

import (
	"encoding/json"
	"errors"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/ppp"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/payments"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

var clientCompletableModuleTypes = map[string]bool{
	ModuleTypeVideo:        true,
	ModuleTypePDF:          true,
	ModuleTypeNotes:        true,
	ModuleTypeSystemDesign: true,
}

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
	if err := h.service.CheckGeo(r.Context(), claims.OrgID, claims.UserID, courseID); err != nil {
		writeDomainError(w, err)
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
	if err := h.service.CheckGeo(r.Context(), claims.OrgID, claims.UserID, courseID); err != nil {
		writeDomainError(w, err)
		return
	}
	var req struct {
		Provider   string             `json:"provider"`
		CouponCode string             `json:"coupon_code"`
		Gift       *billing.GiftInput `json:"gift"`
	}
	if r.ContentLength != 0 && !httputil.DecodeJSON(w, r, &req) {
		return
	}

	if req.CouponCode != "" && h.limitCouponAttempts(w, r, claims.UserID) {
		return
	}

	session, err := h.purchaser.StartCheckout(r.Context(), CheckoutRequest{
		OrgID: claims.OrgID, UserID: claims.UserID, CourseID: courseID,
		Provider: req.Provider, CouponCode: req.CouponCode, Gift: req.Gift,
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
		if errors.Is(err, payments.ErrUnsupportedRoute) {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "We can't take payments in your country and currency yet.")
			return
		}

		if errors.Is(err, billing.ErrAddressNeeded) {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"billing": "Add your billing address first."})
			return
		}
		var invalid billing.FieldError
		if errors.As(err, &invalid) {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, invalid)
			return
		}

		if writeCouponError(w, err) {
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, session)
}

func (h *Handler) limitCouponAttempts(w http.ResponseWriter, r *http.Request, userID string) bool {
	return h.allowOrReject(w, r, "coupon", userID, h.cfg.CouponRateLimitMax, h.cfg.CouponRateLimitWindow,
		"Too many coupon attempts. Please try again later.")
}

func (h *Handler) allowOrReject(w http.ResponseWriter, r *http.Request, bucket, userID string, max int, window time.Duration, msg string) bool {
	allowed, retryAfter := h.limiter.Allow(r.Context(), "rl:"+bucket+":"+userID, max, window)
	if allowed {
		return false
	}
	w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retryAfter)))
	httputil.WriteError(w, http.StatusTooManyRequests, msg)
	return true
}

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

var couponErrors = []struct {
	err           error
	status        int
	code, message string
}{
	{coupons.ErrNotFound, http.StatusNotFound, "coupon_not_found", "Invalid coupon code."},
	{coupons.ErrInactive, http.StatusUnprocessableEntity, "coupon_inactive", "This coupon is no longer active."},
	{coupons.ErrNotStarted, http.StatusUnprocessableEntity, "coupon_not_started", "This coupon is not active yet."},
	{coupons.ErrExpired, http.StatusUnprocessableEntity, "coupon_expired", "This coupon has expired."},
	{coupons.ErrExhausted, http.StatusUnprocessableEntity, "coupon_exhausted", "This coupon has reached its redemption limit."},
	{coupons.ErrUserLimit, http.StatusUnprocessableEntity, "coupon_user_limit", "You've already used this coupon as many times as it allows."},
	{coupons.ErrBelowMinimum, http.StatusUnprocessableEntity, "coupon_below_minimum", "This course's price is below the coupon's minimum purchase."},
}

func writeCouponError(w http.ResponseWriter, err error) bool {
	for _, ce := range couponErrors {
		if errors.Is(err, ce.err) {
			httputil.WriteErrorCode(w, ce.status, ce.code, ce.message)
			return true
		}
	}
	return false
}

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
	if h.service.pricing != nil {
		q, err := h.service.pricing.QuoteCourse(r.Context(), claims.OrgID, courseID, course.PriceCents)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not apply coupon.")
			return
		}
		if price := ppp.Best(course.PriceCents, q, preview.DiscountCents); price.DiscountType == ppp.DiscountTypePPP {
			preview.DiscountCents, preview.FinalAmountCents, preview.RegionalPriceWins = price.DiscountCents, price.AmountCents, true
		}
	}
	httputil.WriteJSON(w, http.StatusOK, preview)
}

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

func (h *Handler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Status              string `json:"status"`
		LastPositionSeconds int    `json:"last_position_seconds"`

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
	if (attempt.IsCorrect || attempt.WrongTries >= explainAfterWrongTries) && m.ContentBody != nil {
		resp.Explanation = knowledgeCheckExplanation(*m.ContentBody, req.QuestionID)
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

const explainAfterWrongTries = 2

type checkAttemptResponse struct {
	LessonCheckAttempt
	Explanation string `json:"explanation,omitempty"`
}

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
