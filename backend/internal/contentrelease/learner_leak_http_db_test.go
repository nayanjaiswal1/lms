package contentrelease_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/labs"
)

// secretSentinels are the grader/solution material of the seeded lab.
var secretSentinels = []string{"VERIFY-SENTINEL", "HINT-SENTINEL", "EXPLAIN-SENTINEL", "SETUP-SENTINEL", "RUN-SENTINEL", "mindforge/lab-k8s"}

// A learner enrolled in a tenant-imported course fetches its lab both ways:
// the task text is served, none of the grader, hint/explanation context, setup
// or run script, nor the image name.
func TestLabFetchForLearnerCarriesNoGraderMaterial(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	b := labArchiveWith(t, canonical.Task{IDKey: "t1", Title: "T", Points: 10, Description: "visible task text",
		VerificationScript: "VERIFY-SENTINEL", HintContext: "HINT-SENTINEL", ExplanationContext: "EXPLAIN-SENTINEL"}, "SETUP-SENTINEL", "RUN-SENTINEL")
	rel := h.ingestLive(t, h.orgA, b)
	_, err := h.pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, h.member, rel.CourseID)
	require.NoError(t, err)
	var labID, moduleID string
	require.NoError(t, h.pool.QueryRow(ctx, `SELECT lab_id::text, id::text FROM course_modules WHERE course_id = $1 AND lab_id IS NOT NULL`, rel.CourseID).Scan(&labID, &moduleID))

	repo := labs.NewRepo(h.pool)
	coursesSvc := courses.NewService(courses.NewRepo(h.pool), nil, nil, nil, nil, nil)
	lh := labs.NewHandler(repo, labs.NewService(repo, nil, nil, h.pool, nil, coursesSvc, nil, nil, nil, "", nil, nil), h.pool, nil, "", "", nil)
	r := chi.NewRouter()
	lh.RegisterRoutes(r, nil)

	for _, path := range []string{"/api/labs/" + labID, "/api/modules/" + moduleID + "/lab"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: h.member, OrgID: h.orgA}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, path+rec.Body.String())
		require.Contains(t, rec.Body.String(), "visible task text", path)
		for _, secret := range secretSentinels {
			require.NotContains(t, rec.Body.String(), secret, path)
		}
	}
}

// The release endpoints an org member with content.read can reach return the
// release row only, never bundle blob content (lessons, lab scripts, graders).
func TestReleaseListCarriesNoBundleContent(t *testing.T) {
	h := setupHTTP(t)
	b := labArchiveWith(t, canonical.Task{IDKey: "t1", Title: "T", Points: 10, Description: "d",
		VerificationScript: "VERIFY-SENTINEL", HintContext: "HINT-SENTINEL", ExplanationContext: "EXPLAIN-SENTINEL"}, "SETUP-SENTINEL", "RUN-SENTINEL")
	h.ingestLive(t, h.orgA, b)

	rec := h.do(h.admin, http.MethodGet, "/api/orgs/"+h.orgA+"/content/releases", nil, "")
	require.Equal(t, http.StatusOK, rec.Code)
	for _, secret := range secretSentinels {
		require.NotContains(t, rec.Body.String(), secret)
	}
	page := decode[struct {
		Items []map[string]json.RawMessage `json:"items"`
	}](t, rec)
	require.Len(t, page.Items, 1)
	var keys []string
	for k := range page.Items[0] {
		keys = append(keys, k)
	}
	require.ElementsMatch(t, []string{"id", "course_id", "seq", "digest", "status", "created_at"}, keys)

	// A member without content.read gets nothing at all.
	rec = h.do(h.member, http.MethodGet, "/api/orgs/"+h.orgA+"/content/releases", nil, "")
	require.Equal(t, http.StatusForbidden, rec.Code)
	require.False(t, strings.Contains(rec.Body.String(), "SENTINEL"))
}
