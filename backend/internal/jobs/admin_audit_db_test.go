package jobs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Every platform-admin job mutation writes its audit row in the same
// transaction; a refused one (wrong state, unknown job) writes none.
func TestAdminJobMutationsAreAudited(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	h := &HTTPHandler{pool: pool}

	var admin, orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role) VALUES ($1, 'ja', 'super_admin') RETURNING id`, "ja@"+testdomain.Domain).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, status) VALUES ('J Org', 'j-org', 'active') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	seed := func(status string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO jobs (handler, status, org_id) VALUES ('test.h', $1, $2) RETURNING id`, status, orgID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	queued, dead := seed("queued"), seed("dead")

	r := chi.NewRouter()
	r.Post("/jobs/{jobID}/cancel", h.handleAdminCancelJob)
	r.Post("/jobs/{jobID}/force-retry", h.handleAdminForceRetry)
	r.Patch("/orgs/{id}/job-quotas", h.handleAdminUpdateQuota)
	r.Post("/orgs/{id}/jobs/pause-all", h.handleAdminPauseAll)
	do := func(method, path, body string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: admin}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s = %d (%s), want %d", method, path, rec.Code, rec.Body.String(), want)
		}
	}

	do(http.MethodPost, "/jobs/"+dead+"/cancel", "", http.StatusConflict)        // not cancellable
	do(http.MethodPost, "/jobs/"+queued+"/cancel", "", http.StatusOK)            // audited
	do(http.MethodPost, "/jobs/"+queued+"/force-retry", "", http.StatusConflict) // cancelled: not retryable
	do(http.MethodPost, "/jobs/"+dead+"/force-retry", "", http.StatusOK)         // audited
	do(http.MethodPatch, "/orgs/"+orgID+"/job-quotas", `{"max_concurrent":2,"max_queued":10,"priority_floor":5}`, http.StatusOK)
	do(http.MethodPost, "/orgs/"+orgID+"/jobs/pause-all", "", http.StatusOK)

	want := []string{
		"job.cancelled job:" + queued,
		"job.force_retried job:" + dead,
		"job_quota.updated org:" + orgID,
		"jobs.paused_all org:" + orgID,
	}
	if got := auditassert.Rows(t, pool, admin); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}
