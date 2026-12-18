package courses

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxWishlistChanges = 100

func (h *Handler) GetWishlist(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rows, err := h.repo.Pool().Query(r.Context(),
		`SELECT w.course_id::text FROM course_wishlist w
		 JOIN courses c ON c.id = w.course_id AND c.org_id = w.org_id
		 WHERE w.user_id = $1 AND w.org_id = $2
		 ORDER BY w.created_at DESC LIMIT 200`, claims.UserID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load wishlist.")
		return
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load wishlist.")
			return
		}
		ids = append(ids, id)
	}
	if rows.Err() != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load wishlist.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"course_ids": ids})
}

func (h *Handler) SetWishlist(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Changes map[string]bool `json:"changes"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Changes) == 0 || len(req.Changes) > maxWishlistChanges {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity,
			map[string]string{"changes": fmt.Sprintf("Send between 1 and %d wishlist changes.", maxWishlistChanges)})
		return
	}
	for id := range req.Changes {
		if _, err := uuid.Parse(id); err != nil {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"changes": "Invalid course id."})
			return
		}
	}
	err := pgx.BeginFunc(r.Context(), h.repo.Pool(), func(tx pgx.Tx) error {
		for id, on := range req.Changes {
			query := `DELETE FROM course_wishlist WHERE user_id = $1 AND org_id = $2 AND course_id = $3`
			if on {
				query = `INSERT INTO course_wishlist (user_id, org_id, course_id)
				         SELECT $1, $2, c.id FROM courses c WHERE c.id = $3 AND c.org_id = $2
				         ON CONFLICT (user_id, course_id) DO NOTHING`
			}
			if _, err := tx.Exec(r.Context(), query, claims.UserID, claims.OrgID, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not update wishlist.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, req.Changes)
}
