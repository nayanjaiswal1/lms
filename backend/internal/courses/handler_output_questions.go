package courses

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

type OutputQuestion struct {
	ID             string          `json:"id"`
	Topic          string          `json:"topic"`
	Language       string          `json:"language"`
	Difficulty     string          `json:"difficulty"`
	Prompt         string          `json:"prompt"`
	Code           string          `json:"code"`
	ExpectedOutput string          `json:"expected_output"`
	Options        json.RawMessage `json:"options"`
	Explanation    string          `json:"explanation"`
}

func (r *Repo) ListOutputQuestions(ctx context.Context, courseID string) ([]OutputQuestion, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, topic, language, difficulty, prompt, code, expected_output, options, explanation
		 FROM course_output_questions WHERE course_id = $1 ORDER BY position`, courseID)
	if err != nil {
		return nil, fmt.Errorf("courses: list output questions: %w", err)
	}
	defer rows.Close()
	out := []OutputQuestion{}
	for rows.Next() {
		var q OutputQuestion
		if err := rows.Scan(&q.ID, &q.Topic, &q.Language, &q.Difficulty, &q.Prompt, &q.Code, &q.ExpectedOutput, &q.Options, &q.Explanation); err != nil {
			return nil, fmt.Errorf("courses: scan output question: %w", err)
		}
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courses: list output questions: %w", err)
	}
	return out, nil
}

func (r *Repo) courseInOrg(ctx context.Context, orgID, courseID string) (bool, error) {
	var ok bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM courses WHERE id = $1 AND org_id = $2)`, courseID, orgID).Scan(&ok); err != nil {
		return false, fmt.Errorf("courses: course in org: %w", err)
	}
	return ok, nil
}

func (h *Handler) GetOutputQuestions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	if _, err := uuid.Parse(courseID); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid course id.")
		return
	}
	allowed, err := h.repo.IsEnrolled(r.Context(), claims.UserID, courseID)
	if err == nil && !allowed {
		allowed, err = h.repo.IsOrgStaff(r.Context(), claims.OrgID, claims.UserID)
		if err == nil && allowed {
			allowed, err = h.repo.courseInOrg(r.Context(), claims.OrgID, courseID)
		}
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "Enroll in this course to unlock its output questions.")
		return
	}
	qs, err := h.repo.ListOutputQuestions(r.Context(), courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, qs)
}
