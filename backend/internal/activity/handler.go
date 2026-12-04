package activity

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

type Handler struct {
	repo *Repo
}

func New(pool *pgxpool.Pool) *Handler {
	return &Handler{repo: NewRepo(pool)}
}

const (
	tzOffsetBoundMin = 14 * 60
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)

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
