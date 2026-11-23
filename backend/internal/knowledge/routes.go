package knowledge

import (
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
)

const defaultPageSize = 50

var allStatuses = []Status{StatusNew, StatusLearning, StatusGap, StatusStuck, StatusTaught, StatusFixed, StatusMastered, StatusKnown, StatusSuppressed}

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound: {Status: http.StatusNotFound, Message: "Point not found."},
	ErrInvalid:  {Status: http.StatusUnprocessableEntity, Message: "Invalid knowledge request."},
}, "Something went wrong.")

// RegisterRoutes mounts the knowledge page endpoints under the caller's
// authenticated group, guarded by perm (the caller passes practice.PermUse;
// practice imports this package, so it cannot be named here) and applies the
// knowledge_memory feature gate.
func (s *Service) RegisterRoutes(r chi.Router, authzSvc *authz.Service, perm string) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, perm))
		r.Get("/api/knowledge/clusters", s.handleClusters)
		r.Get("/api/knowledge/points", s.handlePoints)
		r.Patch("/api/knowledge/points", s.handleEdit)
	})
}

func (s *Service) handleClusters(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := s.Clusters(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) handlePoints(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	status := Status(httputil.QueryStr(r, "status"))
	if status != "" && !slices.Contains(allStatuses, status) {
		writeDomainError(w, ErrInvalid)
		return
	}
	f := PointFilter{Cluster: httputil.QueryStr(r, "cluster"), Status: status}
	out, err := s.List(r.Context(), claims.UserID, f,
		httputil.QueryLimit(r, defaultPageSize, maxPageSize), httputil.QueryIntNonNegative(r, "offset", 0))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) handleEdit(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Edits []Edit `json:"edits"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	out, err := s.Edit(r.Context(), claims.UserID, req.Edits)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}
