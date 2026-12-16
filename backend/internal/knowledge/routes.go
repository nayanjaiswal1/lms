package knowledge

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
)

const defaultPageSize = 50

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:  {Status: http.StatusNotFound, Message: "Point not found."},
	ErrInvalid:   {Status: http.StatusUnprocessableEntity, Message: "Invalid knowledge request."},
	ErrDuplicate: {Status: http.StatusConflict, Message: "Another section of this concept already says this."},
}, "Something went wrong.")

func (s *Service) RegisterDaysRoute(r chi.Router, authzSvc *authz.Service, perm string) {
	r.With(authz.RequirePermission(authzSvc, perm)).Get("/api/knowledge/days", s.handleDays)
}

func (s *Service) RegisterPathRoutes(r chi.Router, authzSvc *authz.Service, perm string) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, perm))
		r.Use(s.requirePathTopic)
		r.Get("/api/paths/{pid}/topics/{key}", s.handleConcept)
		r.Post("/api/paths/{pid}/topics/{key}/sections", s.handleAddSection)
		r.Patch("/api/paths/{pid}/topics/{key}/sections", s.handleEditSections)
		r.Delete("/api/paths/{pid}/topics/{key}/sections/{id}", s.handleDeleteSection)
	})
}

func (s *Service) requirePathTopic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.RequireClaims(w, r)
		if !ok {
			return
		}
		key, ok := conceptKey(w, r)
		if !ok {
			return
		}
		linked, err := s.repo.pathHasTopic(r.Context(), claims.UserID, chi.URLParam(r, "pid"), key)
		if err != nil || !linked {
			writeNotFound(w, ErrNotFound, "Path topic")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) RegisterRoutes(r chi.Router, authzSvc *authz.Service, perm string) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, perm))
		r.Patch("/api/knowledge/points", s.handleEdit)
		r.Get("/api/knowledge/patterns", s.handlePatterns)
		r.Get("/api/knowledge/learner", s.handleLearner)
		r.Post("/api/notebook/restructure", s.handleRestructure)
		r.Post("/api/notebook/undo", s.handleUndoRestructure)
		r.Put("/api/concepts/preferences", s.handlePrefs)
		r.Get("/api/concepts", s.handleConcepts)
		r.Get("/api/concepts/{key}", s.handleConcept)
		r.Post("/api/concepts/{key}/sections", s.handleAddSection)
		r.Patch("/api/concepts/{key}/sections", s.handleEditSections)
		r.Delete("/api/concepts/{key}/sections/{id}", s.handleDeleteSection)
	})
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

func (s *Service) handleLearner(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := s.Learner(r.Context(), claims.UserID, s.now())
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

func (s *Service) handleDays(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	out, err := s.Days(r.Context(), claims.UserID, DaysFilter{
		Before:  q.Get("before"),
		Subject: q.Get("subject"),
		Concept: q.Get("concept"),
		Query:   strings.TrimSpace(q.Get("q")),
		Types:   splitTypes(q.Get("types")),
		Limit:   httputil.QueryLimit(r, defaultDays, maxDays),
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func writeNotFound(w http.ResponseWriter, err error, what string) {
	if errors.Is(err, ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, what+" not found.")
		return
	}
	writeDomainError(w, err)
}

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
	// Subject is set when the explorer creates a new page inside a folder; empty keeps the topic's own.
	var body struct {
		Section
		Subject string
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	res, err := s.AddSections(r.Context(), SectionsRequest{UserID: claims.UserID, Source: SourceManual, Subject: body.Subject, Concept: key, Exact: true, Sections: []Section{body.Section}})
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

func (s *Service) handleRestructure(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req Restructure
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	out, err := s.Restructure(r.Context(), claims.UserID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) handleUndoRestructure(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	label, err := s.UndoRestructure(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"undone": label})
}

func splitTypes(raw string) []string {
	out := []string{}
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}
