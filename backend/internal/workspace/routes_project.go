package workspace

import (
	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/groups"
)

// RegisterGroupProjectRoutes mounts the group-project workspace routes. They
// belong to the GitLab integration, so the caller (internal/api/router.go)
// mounts them inside the gitlab_integration feature-flag group. Gated on
// projects.manage plus mentor access to the project's group, like the gitlab
// group-project routes.
func (h *Handler) RegisterGroupProjectRoutes(r chi.Router, perms *authz.Service) {
	r.With(
		authz.RequirePermission(perms, "projects.manage"),
		h.service.gitlab.RequireProjectAccess("projectID", groups.LevelMentor),
	).Post("/api/group-projects/{projectID}/workspaces", h.CreateAssignmentWorkspace)
}
