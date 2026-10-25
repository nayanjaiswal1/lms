package courses

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// maxReviewCommentRunes bounds the optional written review.
const maxReviewCommentRunes = 2000

// validateReview checks a submitted rating and optional comment, returning field errors (nil when valid).
func validateReview(rating int, comment string) map[string]string {
	errs := map[string]string{}
	if rating < 1 || rating > 5 {
		errs["rating"] = "Rating must be between 1 and 5."
	}
	if utf8.RuneCountInString(comment) > maxReviewCommentRunes {
		errs["comment"] = "Keep your review under 2000 characters."
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// SubmitReview creates or updates the authenticated student's star rating
// for a course. Only enrolled students may rate — this keeps the aggregate
// shown on course cards tied to verified course access.
func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.Comment = strings.TrimSpace(req.Comment)
	if errs := validateReview(req.Rating, req.Comment); errs != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, errs)
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	enrolled, err := h.repo.IsEnrolled(r.Context(), claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !enrolled {
		httputil.WriteError(w, http.StatusForbidden, "Enroll in this course before rating it.")
		return
	}
	rev, err := h.repo.UpsertReview(r.Context(), CourseReview{
		CourseID: courseID,
		UserID:   claims.UserID,
		Rating:   req.Rating,
		Comment:  req.Comment,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rev)
}

// GetMyReview returns the authenticated user's existing rating for a course,
// so the client can pre-select their star choice. 404 if they haven't rated yet.
func (h *Handler) GetMyReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rev, err := h.repo.GetMyReview(r.Context(), claims.UserID, httputil.URLParam(r, "courseID"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"rating": nil})
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"rating": rev.Rating, "comment": rev.Comment})
}
