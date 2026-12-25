package experiments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestVariantIsStableLoggedOnceAndSentWithoutPersonalData(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	svc := New(pool, NewSink("phc_test", "secret"))
	ids := make([]string, 200)
	for i := range ids {
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id::text`, fmt.Sprintf("u%d@%s", i, testdomain.Domain)).Scan(&ids[i]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Variant(ctx, ids[0], "nope"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("unknown experiment: %v", err)
	}
	if v, err := svc.Variant(ctx, ids[0], "course_cta"); err != nil || v != Control {
		t.Fatalf("before the start = %q, %v", v, err)
	}
	for range 2 {
		if err := svc.SetRunning(ctx, ids[0], "course_cta", true); err != nil {
			t.Fatal(err)
		}
	}
	first := map[string]string{}
	split := map[string]int{}
	for range 2 {
		for _, id := range ids {
			v, err := svc.Variant(ctx, id, "course_cta")
			if err != nil {
				t.Fatal(err)
			}
			if first[id] != "" && first[id] != v {
				t.Fatalf("variant moved from %s to %s", first[id], v)
			}
			if first[id] == "" {
				split[v]++
			}
			first[id] = v
		}
	}
	if split[Control] < 60 || split["start"] < 60 {
		t.Fatalf("lopsided split: %v", split)
	}
	var exposures, queued, audits int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM experiment_exposures), (SELECT count(*) FROM jobs WHERE handler = $1),
	                                     (SELECT count(*) FROM platform_audit_logs WHERE action = 'experiment.started')`, HandlerCapture).Scan(&exposures, &queued, &audits); err != nil {
		t.Fatal(err)
	}
	if exposures != len(ids) || queued != len(ids) || audits != 1 {
		t.Fatalf("exposures = %d, queued = %d, audits = %d", exposures, queued, audits)
	}

	var payload json.RawMessage
	if err := pool.QueryRow(ctx, `SELECT payload FROM jobs WHERE handler = $1 LIMIT 1`, HandlerCapture).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		sent = r.URL.Path + string(b)
	}))
	defer srv.Close()
	if err := NewCaptureHandler("phc_test", srv.URL+"/").Handle(ctx, jobs.Job{Payload: payload}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sent, "/capture/{") || !strings.Contains(sent, `"api_key":"phc_test"`) || strings.Contains(sent, testdomain.Domain) {
		t.Fatalf("sent %s", sent)
	}
	for _, id := range ids {
		if strings.Contains(sent, id) {
			t.Fatal("the event holds a user id")
		}
	}
}
