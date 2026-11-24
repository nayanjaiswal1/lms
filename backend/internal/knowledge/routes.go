package knowledge

import (
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
)

const defaultPageSize = 50

var allStatuses = []Status{StatusNew, StatusLearning, StatusGap, StatusStuck, StatusTaught, StatusFixed, StatusMastered, StatusKnown, StatusSuppressed}

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:  {Status: http.StatusNotFound, Message: "Point not found."},
	ErrInvalid:   {Status: http.StatusUnprocessableEntity, Message: "Invalid knowledge request."},
	ErrDuplicate: {Status: http.StatusConflict, Message: "Another section of this concept already says this."},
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
		r.Get("/api/knowledge/patterns", s.handlePatterns)
		r.Get("/api/concepts/subjects", s.handleSubjects)
		r.Put("/api/concepts/preferences", s.handlePrefs)
		r.Get("/api/concepts", s.handleConcepts)
		r.Get("/api/concepts/{key}", s.handleConcept)
		r.Post("/api/concepts/{key}/sections", s.handleAddSection)
		r.Patch("/api/concepts/{key}/sections", s.handleEditSections)
		r.Delete("/api/concepts/{key}/sections/{id}", s.handleDeleteSection)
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

func (s *Service) handlePatterns(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := s.Patterns(r.Context(), claims.UserID)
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

func (s *Service) handleSubjects(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := s.Subjects(r.Context(), claims.UserID, httputil.QueryStr(r, "cursor"), httputil.QueryLimit(r, defaultPageSize, maxPageSize))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) handleConcepts(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := s.Concepts(r.Context(), claims.UserID, httputil.QueryStr(r, "subject"), httputil.QueryStr(r, "q"),
		httputil.QueryStr(r, "cursor"), httputil.QueryLimit(r, defaultPageSize, maxPageSize))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

// writeNotFound answers ErrNotFound with the missing resource's name, else defers
// to writeDomainError.
func writeNotFound(w http.ResponseWriter, err error, what string) {
	if errors.Is(err, ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, what+" not found.")
		return
	}
	writeDomainError(w, err)
}

// conceptKey reads the {key} path segment. Concept keys contain "/" and "%", so
// clients percent-encode them once and chi then routes on RawPath and leaves
// the param encoded; decode exactly once. Without RawPath chi already decoded
// it, and decoding again would corrupt keys such as "100% coverage".
func conceptKey(w http.ResponseWriter, r *http.Request) (string, bool) {
	key := chi.URLParam(r, "key")
	if r.URL.RawPath != "" {
		var err error
		if key, err = url.PathUnescape(key); err != nil {
			writeDomainError(w, ErrInvalid)
			return "", false
		}
	}
	if key == "" {
		writeDomainError(w, ErrInvalid)
		return "", false
	}
	return key, true
}

func (s *Service) handleConcept(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	key, ok := conceptKey(w, r)
	if !ok {
		return
	}
	out, err := s.Concept(r.Context(), claims.UserID, key)
	if err != nil {
		writeNotFound(w, err, "Concept")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) handleAddSection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	key, ok := conceptKey(w, r)
	if !ok {
		return
	}
	var sec Section
	if !httputil.DecodeJSON(w, r, &sec) {
		return
	}
	res, err := s.AddSections(r.Context(), SectionsRequest{UserID: claims.UserID, Source: SourceManual, Concept: key, Exact: true, Sections: []Section{sec}})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if res.SkippedDuplicates > 0 {
		writeDomainError(w, ErrDuplicate)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, res)
}

func (s *Service) handleEditSections(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	key, ok := conceptKey(w, r)
	if !ok {
		return
	}
	var req SectionsEdit
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	out, err := s.EditSections(r.Context(), claims.UserID, key, req)
	if err != nil {
		writeNotFound(w, err, "Section")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) handleDeleteSection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	key, ok := conceptKey(w, r)
	if !ok {
		return
	}
	if err := s.DeleteSection(r.Context(), claims.UserID, key, chi.URLParam(r, "id")); err != nil {
		writeNotFound(w, err, "Section")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handlePrefs(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req NotebookPrefs
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	out, err := s.SaveNotebookPrefs(r.Context(), claims.UserID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}
