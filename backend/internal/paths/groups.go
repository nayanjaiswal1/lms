package paths

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// ErrGroupExists: renaming a phase or milestone to a name a sibling already has.
var ErrGroupExists = errors.New("paths: group name already used")

// maxGroupSpan caps estimated_weeks and estimated_hours.
const maxGroupSpan = 1000

// UpdateGroupRequest is the body for PATCH /api/paths/:id/groups: it edits one phase ([phase]) or
// milestone ([phase, milestone]). Nil fields stay; "" clears Description, 0 clears a span.
type UpdateGroupRequest struct {
	Path           []string `json:"path"`
	Name           *string  `json:"name,omitempty"`
	Description    *string  `json:"description,omitempty"`
	EstimatedWeeks *int     `json:"estimated_weeks,omitempty"` // phases only
	EstimatedHours *int     `json:"estimated_hours,omitempty"` // milestones only
}

// validate returns the field errors of the request.
func (q UpdateGroupRequest) validate() map[string]string {
	fields := map[string]string{}
	if len(q.Path) < 1 || len(q.Path) > 2 {
		fields["path"] = "path must be a phase or a phase and a milestone."
	}
	names := q.Path
	if q.Name != nil {
		names = append(append([]string{}, q.Path...), *q.Name)
	}
	for _, g := range names {
		if strings.TrimSpace(g) == "" || strings.Contains(g, "/") || utf8.RuneCountInString(g) > maxItemTitleLen {
			fields["name"] = fmt.Sprintf("names must be 1 to %d characters and contain no \"/\".", maxItemTitleLen)
		}
	}
	if q.Description != nil && utf8.RuneCountInString(*q.Description) > maxGeneratedDescLen {
		fields["description"] = fmt.Sprintf("description must be %d characters or fewer.", maxGeneratedDescLen)
	}
	if q.EstimatedWeeks != nil && (len(q.Path) != 1 || *q.EstimatedWeeks < 0 || *q.EstimatedWeeks > maxGroupSpan) {
		fields["estimated_weeks"] = fmt.Sprintf("estimated_weeks applies to phases, from 0 to %d.", maxGroupSpan)
	}
	if q.EstimatedHours != nil && (len(q.Path) != 2 || *q.EstimatedHours < 0 || *q.EstimatedHours > maxGroupSpan) {
		fields["estimated_hours"] = fmt.Sprintf("estimated_hours applies to milestones, from 0 to %d.", maxGroupSpan)
	}
	return fields
}

// UpdateGroup renames a phase or milestone and sets its description and span. Renaming moves the group's
// items and its group_meta entries (a phase's milestones included) in one transaction. Caller must verify
// ownership first.
func (r *Repo) UpdateGroup(ctx context.Context, pathID string, req UpdateGroupRequest) (map[string]GroupMeta, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("paths: update group: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var meta map[string]GroupMeta
	err = tx.QueryRow(ctx,
		`SELECT group_meta FROM paths WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, pathID).Scan(&meta)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("paths: update group: lock: %w", err)
	}

	depth := len(req.Path)
	var found int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM path_items WHERE path_id = $1 AND group_path[1:$2] = $3::text[]`,
		pathID, depth, req.Path).Scan(&found); err != nil {
		return nil, fmt.Errorf("paths: update group: find: %w", err)
	}
	if found == 0 {
		return nil, ErrNotFound
	}

	newPath := append([]string{}, req.Path...)
	if req.Name != nil && *req.Name != req.Path[depth-1] {
		newPath[depth-1] = *req.Name
		var clash int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM path_items WHERE path_id = $1 AND group_path[1:$2] = $3::text[]`,
			pathID, depth, newPath).Scan(&clash); err != nil {
			return nil, fmt.Errorf("paths: update group: clash: %w", err)
		}
		if clash > 0 {
			return nil, ErrGroupExists
		}
		// a phase keeps its milestones (the tail), a milestone is the last level
		if _, err := tx.Exec(ctx,
			`UPDATE path_items SET group_path = $4::text[] || group_path[$2 + 1:]
			  WHERE path_id = $1 AND group_path[1:$2] = $3::text[]`,
			pathID, depth, req.Path, newPath); err != nil {
			return nil, fmt.Errorf("paths: update group: rename items: %w", err)
		}
		meta = rekeyGroupMeta(meta, groupKey(req.Path...), groupKey(newPath...))
	}

	key := groupKey(newPath...)
	m := meta[key]
	if req.Description != nil {
		m.Description = optText(*req.Description)
	}
	if req.EstimatedWeeks != nil {
		m.EstimatedWeeks = optPositive(*req.EstimatedWeeks)
	}
	if req.EstimatedHours != nil {
		m.EstimatedHours = optPositive(*req.EstimatedHours)
	}
	if meta == nil {
		meta = map[string]GroupMeta{}
	}
	meta[key] = m

	if _, err := tx.Exec(ctx, `UPDATE paths SET group_meta = $2, updated_at = now() WHERE id = $1`, pathID, meta); err != nil {
		return nil, fmt.Errorf("paths: update group: save meta: %w", err)
	}
	if err := markDefined(ctx, tx, pathID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("paths: update group: commit: %w", err)
	}
	return meta, nil
}

// rekeyGroupMeta moves the entry at from, and every entry below it ("from/..."), to to.
func rekeyGroupMeta(meta map[string]GroupMeta, from, to string) map[string]GroupMeta {
	out := make(map[string]GroupMeta, len(meta))
	for k, v := range meta {
		switch {
		case k == from:
			k = to
		case strings.HasPrefix(k, from+"/"):
			k = to + strings.TrimPrefix(k, from)
		}
		out[k] = v
	}
	return out
}

// UpdateGroup handles PATCH /api/paths/:id/groups.
func (h *Handler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	if !h.requireOwner(w, r, claims.UserID, pathID) {
		return
	}
	var req UpdateGroupRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := req.validate(); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	meta, err := h.repo.UpdateGroup(r.Context(), pathID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"group_meta": meta})
}
