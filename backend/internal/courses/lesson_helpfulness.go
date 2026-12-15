package courses

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
)

const (
	helpfulMinVotes   = 5
	helpfulFlagBelow  = 60
	helpfulReasonsMax = 3
)

type LessonHelpfulness struct {
	ModuleID   string   `json:"module_id"`
	Title      string   `json:"title"`
	Helpful    int      `json:"helpful"`
	NotHelpful int      `json:"not_helpful"`
	HelpfulPct *int     `json:"helpful_pct"`
	Flagged    bool     `json:"flagged"`
	Reasons    []string `json:"reasons"`
}

func rateHelpfulness(l *LessonHelpfulness) {
	votes := l.Helpful + l.NotHelpful
	if votes < helpfulMinVotes {
		return
	}
	pct := l.Helpful * 100 / votes
	l.HelpfulPct = &pct
	l.Flagged = pct < helpfulFlagBelow
}

func (r *Repo) LessonHelpfulness(ctx context.Context, orgID, courseID string, limit, offset int) ([]LessonHelpfulness, int, error) {
	if err := r.ownsCourse(ctx, orgID, courseID); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, `
WITH votes AS (
	SELECT cm.id, cm.title, cm.position,
	       count(*) FILTER (WHERE f.helpful)::int AS up,
	       count(*) FILTER (WHERE NOT f.helpful)::int AS down
	FROM course_modules cm
	JOIN feedback f ON f.kind = 'helpful' AND f.subject_type = 'module' AND f.subject_id = cm.id
	               AND f.org_id = $2 AND f.helpful IS NOT NULL
	WHERE cm.course_id = $1 AND cm.deleted_at IS NULL
	GROUP BY cm.id
)
SELECT v.id, v.title, v.up, v.down,
       COALESCE((SELECT array_agg(x.comment)
                 FROM (SELECT d.comment FROM feedback d
                       WHERE d.kind = 'helpful' AND d.subject_type = 'module' AND d.subject_id = v.id
                         AND d.org_id = $2 AND NOT d.helpful AND COALESCE(d.comment, '') <> ''
                       ORDER BY d.updated_at DESC LIMIT $3) x), '{}'),
       (count(*) OVER())::int
FROM votes v
ORDER BY CASE WHEN v.up + v.down >= $4 THEN v.up * 100 / (v.up + v.down) ELSE 101 END, v.position, v.id
LIMIT $5 OFFSET $6`, courseID, orgID, helpfulReasonsMax, helpfulMinVotes, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("courses: lesson helpfulness: %w", err)
	}
	total := 0
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (LessonHelpfulness, error) {
		var l LessonHelpfulness
		if err := row.Scan(&l.ModuleID, &l.Title, &l.Helpful, &l.NotHelpful, &l.Reasons, &total); err != nil {
			return l, err
		}
		rateHelpfulness(&l)
		return l, nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("courses: lesson helpfulness: %w", err)
	}
	return out, total, nil
}

func (h *Handler) CourseLessonHelpfulness(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID, ok := analyticsCourseID(w, r)
	if !ok {
		return
	}
	errs := map[string]string{}
	limit := boundedInt(r, "limit", defaultQuestionsLimit, 1, maxAnalyticsLimit, errs)
	offset := boundedInt(r, "offset", 0, 0, maxOffset, errs)
	if rejectInvalid(w, errs) {
		return
	}
	lessons, total, err := h.repo.LessonHelpfulness(r.Context(), claims.OrgID, courseID, limit, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"lessons": lessons, "total": total, "limit": limit, "offset": offset,
		"min_votes": helpfulMinVotes, "flag_below_pct": helpfulFlagBelow,
	})
}
