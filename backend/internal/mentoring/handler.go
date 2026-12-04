package mentoring

import (
	"net/http"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/tickets"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	PermissionAssignTickets = "mentoring.assign_tickets"
	PermissionManageReports = "mentoring.manage_reports"

	PermissionVerifyMentors = "mentoring.verify_mentors"

	PermissionClaimTickets = "mentoring.claim_tickets"
)

type Handler struct {
	service  *Service
	authzSvc *authz.Service
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:             {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden:            {Status: http.StatusForbidden, Message: "You do not have permission to do that."},
	ErrTicketAlreadyClaimed: {Status: http.StatusConflict, Message: "This ticket has already been claimed."},
	ErrAlreadyPurchased:     {Status: http.StatusConflict, Message: "You have already purchased this course."},
	ErrAlreadyHasMentor:     {Status: http.StatusConflict, Message: "You already have an active mentor request."},
	ErrChangeRequestPending: {Status: http.StatusConflict, Message: "A mentor change request is already pending for this ticket."},
	ErrInvalid:              {Status: http.StatusUnprocessableEntity},

	tickets.ErrNotFound:  {Status: http.StatusNotFound, Message: "Not found."},
	tickets.ErrForbidden: {Status: http.StatusForbidden, Message: "You do not have permission to do that."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")
