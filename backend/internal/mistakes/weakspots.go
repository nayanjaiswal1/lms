package mistakes

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// WeakSpot is one recurring kind of mistake, however many times and wherever
// (path, lesson, free chat) it was logged. Grouping is by category identity
// (categoryKeySQL), so the learner sees one row, not one per phrasing.
type WeakSpot struct {
	Key           string    `json:"key"`
	Category      string    `json:"category"`
	Total         int       `json:"total"`
	Open          int       `json:"open"`
	Status        string    `json:"status"`
	FirstSeen     time.Time `json:"first_seen"`
	LastSeen      time.Time `json:"last_seen"`
	Subjects      []string  `json:"subjects"`
	LatestID      string    `json:"latest_id"`
	OriginalText  string    `json:"original_text"`
	CorrectedText string    `json:"corrected_text"`
}

// WeakSpotFilter narrows Repo.WeakSpots. Statuses empty means all.
type WeakSpotFilter struct {
	Statuses []string
	Subject  *string
	Limit    int
	Offset   int
}

// Group views, matching the page tabs.
var weakSpotViews = map[string][]string{
	"open":      {StatusNew, StatusRecurring},
	"improving": {StatusImproving},
	"resolved":  {StatusResolved},
}

const (
	DefaultWeakSpotLimit = 30
	MaxWeakSpotLimit     = 100
)

// WeakSpots groups the user's mistakes by category identity. A group is
// resolved only when every entry is; otherwise its status is the newest
// unresolved entry's, so one mastered card never hides a live problem.
// It returns up to Limit+1 rows; the extra one is the caller's has-more signal.
func (r *Repo) WeakSpots(ctx context.Context, userID string, f WeakSpotFilter) ([]WeakSpot, error) {
	limit := f.Limit
	if limit <= 0 || limit > MaxWeakSpotLimit {
		limit = DefaultWeakSpotLimit
	}
	rows, err := r.pool.Query(ctx, `
		WITH s AS (`+statusDerivationCTE+`),
		g AS (
			SELECT `+categoryKeySQL("category")+` AS key,
			       (array_agg(category ORDER BY created_at DESC))[1] AS category,
			       COUNT(*) AS total,
			       COUNT(*) FILTER (WHERE status <> '`+StatusResolved+`') AS open,
			       COALESCE((array_agg(status ORDER BY created_at DESC) FILTER (WHERE status <> '`+StatusResolved+`'))[1], '`+StatusResolved+`') AS status,
			       MIN(created_at) AS first_seen,
			       MAX(created_at) AS last_seen,
			       COALESCE(array_agg(DISTINCT subject) FILTER (WHERE subject IS NOT NULL AND subject <> ''), '{}') AS subjects,
			       (array_agg(id::text ORDER BY created_at DESC))[1] AS latest_id,
			       (array_agg(text ORDER BY created_at DESC))[1] AS original_text,
			       COALESCE((array_agg(corrected_text ORDER BY created_at DESC))[1], '') AS corrected_text
			FROM s
			WHERE ($2::text IS NULL OR subject = $2)
			GROUP BY 1
		)
		SELECT key, category, total, open, status, first_seen, last_seen, subjects, latest_id, original_text, corrected_text
		FROM g
		WHERE cardinality($3::text[]) = 0 OR status = ANY($3)
		ORDER BY open DESC, last_seen DESC
		LIMIT $4 OFFSET $5`,
		userID, f.Subject, f.Statuses, limit+1, f.Offset)
	if err != nil {
		return nil, fmt.Errorf("mistakes: weak spots: %w", err)
	}
	defer rows.Close()

	out := []WeakSpot{}
	for rows.Next() {
		var w WeakSpot
		if err := rows.Scan(&w.Key, &w.Category, &w.Total, &w.Open, &w.Status, &w.FirstSeen, &w.LastSeen,
			&w.Subjects, &w.LatestID, &w.OriginalText, &w.CorrectedText); err != nil {
			return nil, fmt.Errorf("mistakes: scan weak spot: %w", err)
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// HandleWeakSpots handles GET /api/mistakes/weak-spots?view=open|improving|resolved&subject=&limit=&offset=.
func (h *Handler) HandleWeakSpots(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	f := WeakSpotFilter{Statuses: []string{}}
	if v := q.Get("view"); v != "" {
		statuses, known := weakSpotViews[v]
		if !known {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"view": "view must be open, improving or resolved."})
			return
		}
		f.Statuses = statuses
	}
	if v := q.Get("subject"); v != "" {
		f.Subject = &v
	}
	f.Limit, _ = strconv.Atoi(q.Get("limit"))
	f.Offset, _ = strconv.Atoi(q.Get("offset"))
	if f.Offset < 0 {
		f.Offset = 0
	}
	page := f.Limit
	if page <= 0 || page > MaxWeakSpotLimit {
		page = DefaultWeakSpotLimit
	}

	spots, err := h.repo.WeakSpots(r.Context(), claims.UserID, f)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	hasMore := len(spots) > page
	if hasMore {
		spots = spots[:page]
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"spots": spots, "has_more": hasMore})
}
