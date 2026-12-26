package tickets

import (
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service  *Service
	authzSvc *authz.Service
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:  {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden: {Status: http.StatusForbidden, Message: "You do not have permission to do that."},
	ErrInvalid:   {Status: http.StatusUnprocessableEntity},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

func (h *Handler) canManage(r *http.Request, userID, orgID, kind string) (bool, error) {
	return h.authzSvc.HasPermission(r.Context(), userID, orgID, ManagePermission[kind])
}

func (h *Handler) canViewQueue(r *http.Request, userID, orgID, kind string) (bool, error) {
	return h.authzSvc.HasPermission(r.Context(), userID, orgID, QueuePermission[kind])
}

func (h *Handler) CreateSupportTicket(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ticket, err := h.service.CreateSupportTicket(r.Context(), claims.OrgID, claims.UserID, req.Subject, req.Message)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, ticket)
}

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	tickets, err := h.service.ListMine(r.Context(), claims.OrgID, claims.UserID, httputil.QueryStrPtr(r, "kind"), p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, tickets)
}

func (h *Handler) ListQueue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind != KindSupport && kind != KindMentorship {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"kind": "kind must be support or mentorship."})
		return
	}
	allowed, err := h.canViewQueue(r, claims.UserID, claims.OrgID, kind)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "You do not have permission to do that.")
		return
	}
	var assignedTo *string
	if r.URL.Query().Get("mine") == "true" {
		assignedTo = &claims.UserID
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	tickets, err := h.service.ListQueue(r.Context(), claims.OrgID, kind, httputil.QueryStrPtr(r, "status"), assignedTo, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, tickets)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ticketID := httputil.URLParam(r, "ticketID")
	kind, err := h.service.Kind(r.Context(), claims.OrgID, ticketID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	canManage, err := h.canManage(r, claims.UserID, claims.OrgID, kind)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	detail, err := h.service.Get(r.Context(), claims.OrgID, ticketID, claims.UserID, canManage)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ticketID := httputil.URLParam(r, "ticketID")
	kind, err := h.service.Kind(r.Context(), claims.OrgID, ticketID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	canManage, err := h.canManage(r, claims.UserID, claims.OrgID, kind)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	messages, err := h.service.ListMessages(r.Context(), claims.OrgID, ticketID, claims.UserID, canManage)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"messages": messages})
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ticketID := httputil.URLParam(r, "ticketID")
	kind, err := h.service.Kind(r.Context(), claims.OrgID, ticketID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	canManage, err := h.canManage(r, claims.UserID, claims.OrgID, kind)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return
	}
	message, err := h.service.SendMessage(r.Context(), claims.OrgID, ticketID, claims.UserID, req.Body, canManage)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, message)
}

func (h *Handler) requireManage(w http.ResponseWriter, r *http.Request, claims *auth.Claims, ticketID string) bool {
	kind, err := h.service.Kind(r.Context(), claims.OrgID, ticketID)
	if err != nil {
		writeDomainError(w, err)
		return false
	}
	canManage, err := h.canManage(r, claims.UserID, claims.OrgID, kind)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Permission check failed.")
		return false
	}
	if !canManage {
		httputil.WriteError(w, http.StatusForbidden, "You do not have permission to do that.")
		return false
	}
	return true
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ticketID := httputil.URLParam(r, "ticketID")
	if !h.requireManage(w, r, claims, ticketID) {
		return
	}
	if err := h.service.repo.Delete(r.Context(), claims.OrgID, ticketID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SetStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ticketID := httputil.URLParam(r, "ticketID")
	if !h.requireManage(w, r, claims, ticketID) {
		return
	}
	ticket, err := h.service.SetStatus(r.Context(), claims.OrgID, ticketID, req.Status, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ticket)
}

func (h *Handler) SetProperties(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Category string `json:"category"`
		Priority string `json:"priority"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ticketID := httputil.URLParam(r, "ticketID")
	if !h.requireManage(w, r, claims, ticketID) {
		return
	}
	ticket, err := h.service.SetProperties(r.Context(), claims.OrgID, ticketID, req.Category, req.Priority)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ticket)
}
