package library

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/labs"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func WriteError(w http.ResponseWriter, err error) { writeDomainError(w, err) }

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:                     {Status: http.StatusNotFound, Message: "Not found."},
	ErrInvalidKind:                  {Status: http.StatusBadRequest, Message: "Invalid kind — must be lab, debug, quiz, or notes."},
	ErrItemNotEligible:              {Status: http.StatusUnprocessableEntity, Message: "This item isn't published/eligible to place yet."},
	courses.ErrNotFound:             {Status: http.StatusNotFound, Message: "Not found."},
	labs.ErrImageNotAllowed:         {Status: http.StatusForbidden, Message: "This lab is not available for your organization."},
	labs.ErrLabNotPublished:         {Status: http.StatusConflict, Message: "Lab is not published."},
	labs.ErrCapacityReached:         {Status: http.StatusTooManyRequests, Message: "Lab capacity reached, try again shortly."},
	labs.ErrFreePoolFull:            {Status: http.StatusTooManyRequests, Message: "Free labs are busy right now, try again in a minute."},
	labs.ErrUserHasActiveSession:    {Status: http.StatusConflict, Message: "You already have a lab running. End it before trying another."},
	labs.ErrSessionActive:           {Status: http.StatusConflict, Message: "You already have a lab running. End it before trying another."},
	labs.ErrLabProvisioningUnstable: {Status: http.StatusServiceUnavailable, Message: "This lab is temporarily unavailable."},
	labs.ErrPlanQuotaExceeded:       {Status: http.StatusForbidden, Message: "Lab quota exceeded for your plan."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong. Please try again.")

func (h *Handler) HandleList(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	var kinds []string
	if raw := q.Get("type"); raw != "" {
		kinds = strings.Split(raw, ",")
	}
	limit, _ := strconv.Atoi(q.Get("limit"))

	page, err := h.service.List(r.Context(), claims.OrgID, ListFilter{
		Kinds:      kinds,
		Search:     strings.TrimSpace(q.Get("q")),
		Cursor:     q.Get("cursor"),
		Limit:      limit,
		Stack:      strings.TrimSpace(q.Get("stack")),
		Category:   strings.TrimSpace(q.Get("category")),
		Difficulty: strings.TrimSpace(q.Get("difficulty")),
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) HandlePreview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	preview, err := h.service.Preview(r.Context(), claims.OrgID, chi.URLParam(r, "kind"), chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, preview)
}

func (h *Handler) HandleTry(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	session, err := h.service.Try(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "kind"), chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusAccepted, session)
}

type attachReqBody struct {
	Kind       string  `json:"kind"`
	ItemID     string  `json:"item_id"`
	Position   *int    `json:"position"`
	Title      *string `json:"title"`
	IsRequired bool    `json:"is_required"`
}

func (h *Handler) HandleAttach(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var body attachReqBody
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	fields := map[string]string{}
	if body.Kind == "" {
		fields["kind"] = "Kind is required."
	}
	if body.ItemID == "" {
		fields["item_id"] = "item_id is required."
	}
	if body.Position != nil && *body.Position < 0 {
		fields["position"] = "Position must be >= 0."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	inserted, err := h.service.Attach(r.Context(), claims.OrgID, claims.UserID, AttachReq{
		SectionID:  chi.URLParam(r, "sectionID"),
		Position:   body.Position,
		Kind:       body.Kind,
		ItemID:     body.ItemID,
		Title:      body.Title,
		IsRequired: body.IsRequired,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, inserted)
}
