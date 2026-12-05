package dedupe

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
)

const (
	permEntries = "content.entries"
	permPaths   = "content.paths"
)

var domainErrors = map[error]httputil.ErrSpec{
	ErrCandidateNotFound: {Status: http.StatusNotFound, Message: "That suggestion is gone or already decided."},
	ErrBatchNotFound:     {Status: http.StatusNotFound, Message: "That merge was already undone."},
	ErrBadKeep:           {Status: http.StatusUnprocessableEntity, Message: "keep must be \"a\" or \"b\"."},
	ErrTooLong:           {Status: http.StatusUnprocessableEntity, Message: "Together these are over 20,000 characters. Trim one first."},
	ErrNotMergeable:      {Status: http.StatusConflict, Message: "These are shared with a sheet you don't own, so they can't be merged here."},
	ErrNothingToMerge:    {Status: http.StatusConflict, Message: "These are already one topic."},
	ErrUndoLater:         {Status: http.StatusConflict, Message: "This was merged again afterwards. Undo that merge first."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

type Handler struct {
	svc   *Service
	authz *authz.Service
}

func NewHandler(svc *Service, authzSvc *authz.Service) *Handler {
	return &Handler{svc: svc, authz: authzSvc}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.With(authz.RequireAnyPermission(h.authz, permEntries, permPaths)).Group(func(r chi.Router) {
		r.Get("/api/review/duplicates", h.list)
		r.Get("/api/review/duplicates/count", h.count)
		r.Post("/api/review/scan", h.scan)
		r.Post("/api/review/duplicates/{id}/merge", h.merge)
		r.Post("/api/review/duplicates/{id}/dismiss", h.dismiss)
		r.Post("/api/review/merges/{batch}/undo", h.undo)
	})
}

func (h *Handler) kinds(w http.ResponseWriter, r *http.Request) (*auth.Claims, []string, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return nil, nil, false
	}
	kinds := []string{CandCategory}
	for perm, kind := range map[string]string{permEntries: CandEntry, permPaths: CandPathItem} {
		has, err := h.authz.HasPermission(r.Context(), claims.UserID, claims.OrgID, perm)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "permission check failed")
			return nil, nil, false
		}
		if has {
			kinds = append(kinds, kind)
		}
	}
	return claims, kinds, true
}

func (h *Handler) allowed(w http.ResponseWriter, r *http.Request, kind string) (*auth.Claims, bool) {
	claims, kinds, ok := h.kinds(w, r)
	if !ok {
		return claims, false
	}
	for _, k := range kinds {
		if k == kind {
			return claims, true
		}
	}
	writeDomainError(w, ErrCandidateNotFound)
	return claims, false
}

type listResponse struct {
	Items      []Candidate `json:"items"`
	NextOffset *int        `json:"next_offset"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, kinds, ok := h.kinds(w, r)
	if !ok {
		return
	}
	if k := r.URL.Query().Get("kind"); k != "" {
		kinds = filterKinds(kinds, k)
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	items, more, err := List(r.Context(), h.svc.pool, claims.UserID, kinds, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	resp := listResponse{Items: items}
	if more {
		next := max(offset, 0) + listLimit
		resp.NextOffset = &next
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func filterKinds(kinds []string, want string) []string {
	for _, k := range kinds {
		if k == want {
			return []string{k}
		}
	}
	return []string{}
}

func (h *Handler) count(w http.ResponseWriter, r *http.Request) {
	claims, kinds, ok := h.kinds(w, r)
	if !ok {
		return
	}
	n, err := Count(r.Context(), h.svc.pool, claims.UserID, kinds)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]int{"count": n})
}

func (h *Handler) scan(w http.ResponseWriter, r *http.Request) {
	claims, kinds, ok := h.kinds(w, r)
	if !ok {
		return
	}
	if _, err := h.svc.M.Scan(r.Context(), claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	n, err := Count(r.Context(), h.svc.pool, claims.UserID, kinds)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]int{"count": n})
}

func (h *Handler) candidateKind(w http.ResponseWriter, r *http.Request) (*auth.Claims, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return claims, false
	}
	var kind string
	if err := h.svc.pool.QueryRow(r.Context(),
		`SELECT kind FROM duplicate_candidates WHERE id::text = $1 AND user_id = $2`, chi.URLParam(r, "id"), claims.UserID).Scan(&kind); err != nil {
		writeDomainError(w, ErrCandidateNotFound)
		return claims, false
	}
	return h.allowed(w, r, kind)
}

func (h *Handler) merge(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.candidateKind(w, r)
	if !ok {
		return
	}
	var req struct {
		Keep string `json:"keep"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.Merge(WithSource(r.Context(), SourceWeb), claims.UserID, chi.URLParam(r, "id"), req.Keep)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) dismiss(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.candidateKind(w, r)
	if !ok {
		return
	}
	if err := Dismiss(r.Context(), h.svc.pool, claims.UserID, chi.URLParam(r, "id")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) undo(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.Undo(r.Context(), claims.UserID, chi.URLParam(r, "batch")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
