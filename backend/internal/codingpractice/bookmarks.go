package codingpractice

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// setBookmarks applies a batch of bookmark changes (problem id → bookmarked) in
// one transaction. Every problem passes the same lesson gate as running it.
func (s *service) setBookmarks(ctx context.Context, l learner, changes map[string]bool) error {
	for id := range changes {
		if _, err := s.problem(ctx, l, id); err != nil {
			return err
		}
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for id, on := range changes {
			query := `DELETE FROM coding_problem_bookmarks WHERE user_id = $1 AND problem_id = $2 AND org_id = $3`
			if on {
				query = `INSERT INTO coding_problem_bookmarks (user_id, problem_id, org_id) VALUES ($1, $2, $3)
				         ON CONFLICT (user_id, problem_id) DO NOTHING`
			}
			if _, err := tx.Exec(ctx, query, l.userID, id, l.orgID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("codingpractice.setBookmarks: %w", err)
	}
	return nil
}

func (h *Handler) bookmarks(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Bookmarks map[string]bool `json:"bookmarks"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Bookmarks) == 0 || len(req.Bookmarks) > listLimit {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity,
			map[string]string{"bookmarks": fmt.Sprintf("Send between 1 and %d bookmark changes.", listLimit)})
		return
	}
	err := h.svc.setBookmarks(r.Context(), learner{claims.OrgID, claims.UserID}, req.Bookmarks)
	write(w, req.Bookmarks, err)
}
