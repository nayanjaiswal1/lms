package assessment

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/testdomain"
)

// Neither public endpoint may hand a candidate their score or verdict when the
// test hides results, including on a repeated submit.
func TestPublicResultsHonourShowResults(t *testing.T) {
	for name, show := range map[string]bool{"shown": true, "hidden": false} {
		t.Run(name, func(t *testing.T) {
			f := newMentorFixture(t)
			ctx := context.Background()
			repo := NewRepo(f.pool)

			var assessmentID string
			require.NoError(t, f.pool.QueryRow(ctx,
				`INSERT INTO assessments (org_id, title, slug, type, status, parent_type, short_code, show_results, created_by)
				 VALUES ($1, 'Hiring', 'hiring', 'mcq', 'published', 'hiring', 'code123', $2, $3) RETURNING id`,
				f.orgID, show, f.instructor).Scan(&assessmentID))
			att, err := repo.CreatePublicAttempt(ctx, assessmentID, "Cand", "candidate@"+testdomain.Domain, nil, 1)
			require.NoError(t, err)

			h := &Handler{repo: repo, service: NewService(repo, nil, nil, nil)}
			router := chi.NewRouter()
			h.RegisterPublicRoutes(router)

			for _, call := range []struct{ method, path, body string }{
				{http.MethodPost, "/api/p/code123/submit", `{"answers":{}}`},
				{http.MethodPost, "/api/p/code123/submit", `{"answers":{}}`},
				{http.MethodGet, "/api/p/code123/result", ""},
			} {
				req := httptest.NewRequest(call.method, call.path, strings.NewReader(call.body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set(attemptTokenHeader, att.SessionToken)
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				require.Equal(t, http.StatusOK, rec.Code, "%s: %s", call.path, rec.Body.String())

				var res struct{ Data map[string]any }
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
				require.Equal(t, show, res.Data["show_results"], "%s", call.path)
				require.Contains(t, res.Data, "duration_sec", "%s", call.path)
				for _, key := range []string{"score", "max_score", "percentage", "passed"} {
					_, present := res.Data[key]
					require.Equal(t, show, present, "%s: %q present", call.path, key)
				}
			}
		})
	}
}
