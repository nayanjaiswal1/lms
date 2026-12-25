package tutor

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/sessions"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxPage = 10_000

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Get("/api/tutor/class", h.class)
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, sessions.PermissionManageBooking))
		r.Get("/api/tutor/students", h.students)
		r.Get("/api/tutor/students/{studentID}", h.student)
	})
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound: {Status: http.StatusNotFound, Message: "Not found."},
}, "Something went wrong.")

func (h *Handler) class(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID, err := h.svc.EnsureClass(r.Context(), claims.OrgID)
	if err != nil {
		writeErr(w, err)
		return
	}
	hosts, err := h.svc.sessions.Repo().ListHosts(r.Context(), claims.OrgID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"group_id": groupID, "teachers": hosts})
}

func (h *Handler) students(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	if len(search) > 200 || page > maxPage {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid search.")
		return
	}
	if _, err := h.svc.EnsureClass(r.Context(), claims.OrgID); err != nil {
		writeErr(w, err)
		return
	}
	items, total, err := h.svc.Students(r.Context(), claims.OrgID, search, page)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page_size": pageSize})
}

func (h *Handler) student(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "studentID")
	if uuid.Validate(id) != nil {
		writeErr(w, ErrNotFound)
		return
	}
	detail, err := h.svc.Student(r.Context(), claims.OrgID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}
