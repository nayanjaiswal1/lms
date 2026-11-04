package activity

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/pagination"
)

// Handler exposes the activity feed over HTTP.
type Handler struct {
	repo *Repo
}

// New constructs the activity domain handler.
func New(pool *pgxpool.Pool) *Handler {
	return &Handler{repo: NewRepo(pool)}
}

const (
	// tzOffsetBoundMin mirrors the tasks API's ?tz= convention (UTC offset in
	// minutes east of UTC, clamped to the real range of UTC-14..UTC+14).
	tzOffsetBoundMin = 14 * 60
)

// List handles GET /api/activity — the caller's own cross-domain timeline,
// newest first. Never org-wide: every branch of the underlying query is
// scoped to claims.UserID (see repo.go's org-scoping note).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)

	// An explicit ?tz= offset wins; otherwise days follow the user's saved timezone.
	var loc *time.Location
	if tzOffsetMin, tzErr := strconv.Atoi(r.URL.Query().Get("tz")); tzErr == nil && tzOffsetMin >= -tzOffsetBoundMin && tzOffsetMin <= tzOffsetBoundMin {
		loc = time.FixedZone("client", tzOffsetMin*60)
	} else {
		saved, err := h.repo.UserLocation(r.Context(), claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch activity.")
			return
		}
		loc = saved
	}

	var cursorAt *time.Time
	at, cursorKey, err := pagination.DecodeCursor(r.URL.Query().Get("cursor"), "activity")
	if err != nil {
		cursorKey = ""
	} else if cursorKey != "" {
		cursorAt = &at
	}

	entries, err := h.repo.List(r.Context(), claims.UserID, claims.OrgID, loc, cursorAt, cursorKey, limit+1)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch activity.")
		return
	}

	page := Page{Entries: entries}
	if len(entries) > limit {
		page.Entries = entries[:limit]
		last := page.Entries[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.OccurredAt, last.Key)
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}
