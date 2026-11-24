package timeline

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/httputil"
)

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrInvalid:          {Status: http.StatusUnprocessableEntity},
	calendar.ErrInvalid: {Status: http.StatusUnprocessableEntity},
}, "Something went wrong.")

// RegisterRoutes mounts GET /api/timeline. Like the calendar API it needs no
// permission code beyond an authenticated active member: every source is the
// caller's own rows.
func (s *Service) RegisterRoutes(r chi.Router) {
	r.Get("/api/timeline", s.handleGet)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	from, err := optTime(r, "from")
	if err != nil {
		writeDomainError(w, err)
		return
	}
	to, err := optTime(r, "to")
	if err != nil {
		writeDomainError(w, err)
		return
	}
	feed, err := s.Get(r.Context(), claims.OrgID, claims.UserID, from, to, httputil.QueryStr(r, "kind"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, feed)
}

// optTime parses an optional RFC3339 query parameter; absent gives the zero time.
func optTime(r *http.Request, key string) (time.Time, error) {
	v := httputil.QueryStr(r, key)
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s must be an RFC3339 timestamp", ErrInvalid, key)
	}
	return t, nil
}
