package courses

import (
	"context"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/testdb"
)

func TestExportCourseAnalyticsCSV(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	h := &Handler{repo: NewRepo(pool)}
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)
	if _, err := pool.Exec(ctx, `UPDATE courses SET title = '=HYPERLINK("x")' WHERE id = $1`, courseID); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/analytics/courses/export.csv", nil)
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{OrgID: orgID}))
	rec := httptest.NewRecorder()
	h.ExportCourseAnalytics(rec, req)

	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("status=%d type=%q", rec.Code, rec.Header().Get("Content-Type"))
	}
	recs, err := csv.NewReader(rec.Body).ReadAll()
	if err != nil || len(recs) < 2 {
		t.Fatalf("csv: %v rows=%d", err, len(recs))
	}
	if recs[0][0] != "Course" || strings.HasPrefix(recs[1][0], "=") {
		t.Fatalf("header=%v first=%q, want header and formula-neutralised title", recs[0], recs[1][0])
	}
}
