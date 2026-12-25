package paths

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	cohortMinPeople = 5
	cohortBandPct   = 10
	cohortDays      = 7
)

type CohortDay struct {
	Day         int `json:"day"`
	FinishedPct int `json:"finished_pct"`
}

type Cohort struct {
	People int         `json:"people"`
	Days   []CohortDay `json:"days"`
}

func (r *Repo) Cohort(ctx context.Context, userID, pathID string) (Cohort, error) {
	out := Cohort{Days: []CohortDay{}}
	today, err := localToday(ctx, r.pool, userID)
	if err != nil {
		return out, err
	}
	var startedOn *string
	var day *int
	var people int
	err = r.pool.QueryRow(ctx,
		`SELECT me.started_on::text, $3::date - me.started_on,
		        (SELECT count(*) FROM user_paths o WHERE o.path_id = me.path_id AND o.started_on = me.started_on)
		   FROM user_paths me WHERE me.user_id = $1 AND me.path_id = $2`,
		userID, pathID, today).Scan(&startedOn, &day, &people)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, fmt.Errorf("paths: cohort: %w", err)
	}
	if startedOn == nil || people < cohortMinPeople {
		return out, nil
	}
	out.People = people

	rows, err := r.pool.Query(ctx,
		`SELECT d.day_offset, avg(CASE WHEN d.finished THEN 100.0 ELSE 0 END)::float8
		   FROM (SELECT o.user_id, si.day_offset, bool_and(COALESCE(`+doneSQL+`, false)) AS finished
		           FROM user_paths o
		           JOIN path_items si ON si.path_id = o.path_id AND si.day_offset IS NOT NULL
		           LEFT JOIN user_topics ut ON ut.topic_key = si.topic_key AND ut.user_id = o.user_id
		          WHERE o.path_id = $1 AND o.started_on = $2::date AND si.day_offset <= $3
		          GROUP BY o.user_id, si.day_offset) d
		  GROUP BY d.day_offset ORDER BY d.day_offset DESC LIMIT $4`,
		pathID, *startedOn, *day, cohortDays)
	if err != nil {
		return out, fmt.Errorf("paths: cohort days: %w", err)
	}
	days, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CohortDay, error) {
		var offset int
		var pct float64
		err := row.Scan(&offset, &pct)
		return CohortDay{Day: offset + 1, FinishedPct: int(math.Round(pct/cohortBandPct)) * cohortBandPct}, err
	})
	if err != nil {
		return out, fmt.Errorf("paths: cohort days: %w", err)
	}
	if len(days) > 0 {
		out.Days = days
	}
	return out, nil
}

func (h *Handler) GetCohort(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		writeDomainError(w, ErrNotFound)
		return
	}
	cohort, err := h.repo.Cohort(r.Context(), claims.UserID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cohort)
}
