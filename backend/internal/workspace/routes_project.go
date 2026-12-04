package workspace

import (
	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/groups"
)

func (h *Handler) RegisterGroupProjectRoutes(r chi.Router, perms *authz.Service) {
	r.With(
		authz.RequirePermission(perms, "projects.manage"),
		h.service.gitlab.RequireProjectAccess("projectID", groups.LevelMentor),
	).Post("/api/group-projects/{projectID}/workspaces", h.CreateAssignmentWorkspace)
}
