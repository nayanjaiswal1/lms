package gitlab

import (
	"net/http"

	"github.com/mindforge/backend/internal/httputil"
)

// Handler exposes the gitlab domain over HTTP. It owns the service.
type Handler struct {
	service *Service
}

// NewHandler builds the gitlab HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ─── shared helpers ──────────────────────────────────────────────────────────

// ctxClaims pulls the authenticated claims or writes 401 and returns false.

// writeDomainError maps domain/service errors to HTTP responses.
var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:              {Status: http.StatusNotFound, Message: "GitLab is not connected for your organization yet."},
	ErrNoOAuthApp:            {Status: http.StatusConflict, Message: "Your organization's GitLab installation has no OAuth application configured yet — ask an admin to add one."},
	ErrStateExpired:          {Status: http.StatusBadRequest, Message: "This connection request expired. Please try again."},
	ErrAlreadyOnTeam:         {Status: http.StatusConflict, Message: "This student is already on a team for this assignment."},
	ErrLateNotAllowed:        {Status: http.StatusConflict, Message: "The due date has passed and late submissions are not allowed for this checkpoint."},
	ErrScoreOutOfRange:       {Status: http.StatusUnprocessableEntity, Message: "Score must be between 0 and 100."},
	ErrConflict:              {Status: http.StatusConflict, Message: "This action conflicts with the current state."},
	ErrInsufficientApprovals: {Status: http.StatusConflict},
	ErrCannotDeleteDefault:   {Status: http.StatusConflict, Message: "This is the default GitLab connection. Set another one as default before deleting it."},
	ErrOverrideNotAllowed:    {Status: http.StatusForbidden, Message: "This organization does not allow per-project GitLab overrides."},
	ErrAssigneeNotOnTeam:     {Status: http.StatusUnprocessableEntity, Message: "The assignee must be a member of this team."},
	ErrGroupNotFound:         {Status: http.StatusNotFound, Message: "Group not found."},
	ErrNotGroupStudent:       {Status: http.StatusUnprocessableEntity, Message: "Team members must be students of the project's group."},
	ErrForbidden:             {Status: http.StatusForbidden, Message: "You do not have access to this project."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong. Please try again.")
