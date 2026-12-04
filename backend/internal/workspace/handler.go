package workspace

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/mindforge/backend/internal/config"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

type Handler struct {
	service *Service
	limiter *ratelimit.Limiter
	cfg     *config.Config
	perms   PermissionChecker
}

func New(d Deps) *Handler {
	return &Handler{service: NewService(d), limiter: d.Limiter, cfg: d.Cfg, perms: d.Perms}
}

func (h *Handler) Service() *Service { return h.service }

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:         {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden:        {Status: http.StatusForbidden, Message: "Your project role does not allow this action."},
	ErrConflict:         {Status: http.StatusConflict},
	ErrSeatsFull:        {Status: http.StatusConflict},
	ErrAlreadyReviewed:  {Status: http.StatusConflict},
	ErrKeyPrefixTaken:   {Status: http.StatusConflict},
	ErrKeyPrefixLocked:  {Status: http.StatusConflict},
	ErrInvalidState:     {Status: http.StatusConflict},
	ErrAlreadyMember:    {Status: http.StatusConflict},
	ErrOwnerCantLeave:   {Status: http.StatusConflict},
	ErrPreconditionFail: {Status: http.StatusConflict},
	ErrNotOrgMember:     {Status: http.StatusConflict, Message: "That user is not an active member of this organization."},
	ErrInvalidInput:     {Status: http.StatusBadRequest},

	ErrStaleVersion:         {Status: http.StatusConflict},
	ErrIllegalHierarchy:     {Status: http.StatusUnprocessableEntity},
	ErrIllegalTransition:    {Status: http.StatusConflict},
	ErrBlockedByOpen:        {Status: http.StatusConflict},
	ErrWipLimit:             {Status: http.StatusConflict},
	ErrLinkCycle:            {Status: http.StatusConflict},
	ErrSoD:                  {Status: http.StatusForbidden},
	ErrBriefNotAgreed:       {Status: http.StatusConflict},
	ErrDocNotApproved:       {Status: http.StatusConflict},
	ErrOnboardingIncomplete: {Status: http.StatusForbidden},
	ErrNotDeletable:         {Status: http.StatusConflict},
	ErrReasonRequired:       {Status: http.StatusUnprocessableEntity},
	ErrTrackLeaderless:      {Status: http.StatusConflict},

	ErrStaleDocVersion:  {Status: http.StatusConflict},
	ErrNoReviewers:      {Status: http.StatusConflict},
	ErrBriefMissing:     {Status: http.StatusConflict},
	ErrQuestionAnswered: {Status: http.StatusConflict},
	ErrTooEarly:         {Status: http.StatusConflict},

	ErrTimeLogCap:    {Status: http.StatusConflict},
	ErrTimeLogLocked: {Status: http.StatusConflict},

	ErrReleaseFrozen:    {Status: http.StatusConflict},
	ErrReleaseNotReady:  {Status: http.StatusConflict},
	ErrSprintsDisabled:  {Status: http.StatusConflict},
	ErrSprintOverlap:    {Status: http.StatusConflict},
	ErrFeedbackClosed:   {Status: http.StatusConflict},
	ErrNoSharedWork:     {Status: http.StatusForbidden},
	ErrCompleteBlocked:  {Status: http.StatusConflict},
	ErrUnfinishedChoice: {Status: http.StatusUnprocessableEntity},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong. Please try again.",
	func(w http.ResponseWriter, err error) bool {
		var fe *FieldError
		if !errors.As(err, &fe) {
			return false
		}
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fe.Fields)
		return true
	},
	func(w http.ResponseWriter, err error) bool {
		var rl *RateLimitError
		if !errors.As(err, &rl) {
			return false
		}
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(rl.RetryAfter)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
		return true
	},

	func(w http.ResponseWriter, err error) bool {
		var ce *ConflictError
		if !errors.As(err, &ce) {
			return false
		}
		httputil.WriteErrorWithData(w, http.StatusConflict, ErrStaleVersion.Error(), ce.Current)
		return true
	},
)

func maskShareToken(p *Project, pc *ProjectCtx) {
	if pc.Role != RoleOwner && !pc.Overseer {
		p.ShareToken = ""
	}
}
