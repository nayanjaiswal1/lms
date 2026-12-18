package labs

import (
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const scoreExportRowLimit = 50000

var scoreExportHeader = []string{
	"Learner", "Email", "Lab", "Sessions", "Completed sessions", "Best score", "Tasks passed", "Last session",
}

func (r *Repo) LabScoreRows(ctx context.Context, orgID string, since time.Time) ([][]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.name, u.email, ld.title,
		       count(s.id)::int,
		       (count(*) FILTER (WHERE s.status = 'completed'))::int,
		       COALESCE(max(s.score), 0),
		       (SELECT count(*) FROM lab_task_completions tc
		         JOIN lab_sessions ts ON ts.id = tc.session_id
		         WHERE ts.user_id = u.id AND ts.lab_id = ld.id AND ts.org_id = $1 AND ts.is_test = false
		           AND ts.started_at >= $2 AND tc.status = 'passed')::int,
		       max(s.started_at)
		FROM lab_sessions s
		JOIN users u ON u.id = s.user_id
		JOIN lab_definitions ld ON ld.id = s.lab_id
		WHERE s.org_id = $1 AND s.is_test = false AND s.started_at >= $2
		GROUP BY u.id, u.name, u.email, ld.id, ld.title
		ORDER BY u.name, ld.title
		LIMIT $3`, orgID, since, scoreExportRowLimit)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.LabScoreRows: %w", err)
	}
	defer rows.Close()
	out := [][]string{}
	for rows.Next() {
		var name, email, title string
		var sessions, completed, best, passed int
		var last time.Time
		if err := rows.Scan(&name, &email, &title, &sessions, &completed, &best, &passed, &last); err != nil {
			return nil, fmt.Errorf("labs.Repo.LabScoreRows scan: %w", err)
		}
		out = append(out, []string{
			httputil.CSVCell(name), httputil.CSVCell(email), httputil.CSVCell(title),
			strconv.Itoa(sessions), strconv.Itoa(completed), strconv.Itoa(best), strconv.Itoa(passed),
			last.UTC().Format(time.RFC3339),
		})
	}
	return out, rows.Err()
}

func (h *Handler) HandleExportLabScores(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	days := 90
	if raw := r.URL.Query().Get("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxUsageWindowDays {
			httputil.WriteError(w, http.StatusBadRequest, "days must be between 1 and 365.")
			return
		}
		days = parsed
	}
	rows, err := h.repo.LabScoreRows(r.Context(), claims.OrgID, time.Now().AddDate(0, 0, -days))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="lab-scores-%s.csv"`, time.Now().UTC().Format(time.DateOnly)))
	cw := csv.NewWriter(w)
	if err := cw.Write(scoreExportHeader); err == nil {
		if err := cw.WriteAll(rows); err != nil {
			slog.ErrorContext(r.Context(), "labs: score export failed", "org_id", claims.OrgID, "error", err)
		}
	}
	cw.Flush()
}
