package orgdata

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/storage"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// memStore is an in-memory storage.PrivateStore.
type memStore struct {
	mu      sync.Mutex
	objects map[string][]byte
	uploads int
}

func newMemStore() *memStore { return &memStore{objects: map[string][]byte{}} }

func (m *memStore) Upload(_ context.Context, key, _ string, r io.Reader, _ int64) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = b
	m.uploads++
	return nil
}
func (m *memStore) Download(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objects[key]
	if !ok {
		return nil, errors.New("missing")
	}
	return b, nil
}
func (m *memStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objects, key)
	return nil
}
func (m *memStore) List(context.Context, string) ([]storage.PrivateObject, error) { return nil, nil }

type world struct {
	pool          *pgxpool.Pool
	store         *memStore
	svc           *Service
	org, otherOrg string
	owner         string
}

// seed builds two orgs that each have a member, group, course, attempt and
// event rows; "Other" rows must never reach org A's export.
func seed(t *testing.T) *world {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	w := &world{pool: pool, store: newMemStore()}
	reg := jobs.NewRegistry()
	reg.Register(HandlerExport, NewExportHandler(pool, w.store))
	w.svc = NewService(pool, w.store, reg)

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	id := func(dst *string, q string, args ...any) { must(pool.QueryRow(ctx, q, args...).Scan(dst)) }
	exec := func(q string, args ...any) { _, err := pool.Exec(ctx, q, args...); must(err) }

	id(&w.org, `INSERT INTO organizations (slug, name) VALUES ('exp-a', 'A') RETURNING id`)
	id(&w.otherOrg, `INSERT INTO organizations (slug, name) VALUES ('exp-b', 'B') RETURNING id`)
	for _, o := range []struct{ org, tag string }{{w.org, "mine"}, {w.otherOrg, "other"}} {
		var u, course, group, assessment, attempt string
		id(&u, `INSERT INTO users (email, name, password_hash) VALUES ($1, $2, 'secret-hash') RETURNING id`, o.tag+"@"+testdomain.Domain, "User "+o.tag)
		exec(`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`, o.org, u)
		id(&group, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, $2, $3, $4) RETURNING id`, o.org, "Group "+o.tag, o.tag, u)
		exec(`INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, group, u)
		id(&course, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, $3, $4) RETURNING id`, o.org, u, "Course "+o.tag, o.tag)
		exec(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, u, course)
		id(&assessment, `INSERT INTO assessments (org_id, title, slug, created_by) VALUES ($1, $2, $3, $4) RETURNING id`, o.org, "Test "+o.tag, o.tag, u)
		id(&attempt, `INSERT INTO assessment_attempts (assessment_id, user_id, org_id, status, score) VALUES ($1, $2, $3, 'evaluated', 7) RETURNING id`, assessment, u, o.org)
		exec(`INSERT INTO attempt_events (attempt_id, user_id, event_type, created_at) VALUES ($1, $2, 'tab_switch', now() - interval '90 days'), ($1, $2, 'copy', now())`, attempt, u)
		exec(`INSERT INTO xp_events (user_id, org_id, xp_amount, reason, created_at) VALUES ($1, $2, 5, 'old', now() - interval '90 days'), ($1, $2, 5, 'new', now())`, u, o.org)
		if o.org == w.org {
			w.owner = u
		}
	}
	return w
}

func readZip(t *testing.T, b []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		_ = rc.Close()
		out[f.Name] = string(data)
	}
	return out
}

// An export holds the org's rows and nothing from another org, and never a password hash.
func TestBuildIsTenantScoped(t *testing.T) {
	w := seed(t)
	var buf bytes.Buffer
	m, err := Build(context.Background(), w.pool, w.org, &buf)
	if err != nil {
		t.Fatal(err)
	}
	files := readZip(t, buf.Bytes())
	for name, want := range map[string]int{"members.csv": 1, "groups.csv": 1, "enrollments.csv": 1, "assessment_results.csv": 1, "content/courses.jsonl": 1} {
		if m.Files[name] != want {
			t.Errorf("%s rows = %d, want %d", name, m.Files[name], want)
		}
	}
	all := ""
	for _, c := range files {
		all += c
	}
	if !strings.Contains(all, "mine@"+testdomain.Domain) {
		t.Fatal("own member missing from export")
	}
	for _, leak := range []string{"other@" + testdomain.Domain, "Course other", "Group other", "Test other", "secret-hash"} {
		if strings.Contains(all, leak) {
			t.Errorf("export contains %q", leak)
		}
	}
	var manifest Manifest
	if err := json.Unmarshal([]byte(files["manifest.json"]), &manifest); err != nil || manifest.OrgID != w.org {
		t.Fatalf("manifest = %+v, err %v", manifest, err)
	}
}

func runExport(t *testing.T, w *world, e Export) {
	t.Helper()
	payload, _ := json.Marshal(exportPayload{ExportID: e.ID, OrgID: w.org})
	if err := NewExportHandler(w.pool, w.store).Handle(context.Background(), jobs.Job{Payload: payload}); err != nil {
		t.Fatal(err)
	}
}

// Running the job twice builds and stores one file; the second run changes nothing.
func TestExportJobIsIdempotent(t *testing.T) {
	w := seed(t)
	ctx := context.Background()
	e, err := w.svc.Request(ctx, w.org, w.owner)
	if err != nil {
		t.Fatal(err)
	}
	runExport(t, w, e)
	var expires1 string
	if err := w.pool.QueryRow(ctx, `SELECT expires_at::text FROM org_data_exports WHERE id = $1`, e.ID).Scan(&expires1); err != nil {
		t.Fatal(err)
	}
	runExport(t, w, e)
	var status, expires2 string
	if err := w.pool.QueryRow(ctx, `SELECT status, expires_at::text FROM org_data_exports WHERE id = $1`, e.ID).Scan(&status, &expires2); err != nil {
		t.Fatal(err)
	}
	if status != exportStatusReady || expires1 != expires2 || w.store.uploads != 1 || len(w.store.objects) != 1 {
		t.Fatalf("status=%s expires %s→%s uploads=%d objects=%d", status, expires1, expires2, w.store.uploads, len(w.store.objects))
	}
}

// One export at a time per org; it is audit-logged; only its own org can download, and only until it expires.
func TestExportRequestAndDownloadRules(t *testing.T) {
	w := seed(t)
	ctx := context.Background()
	e, err := w.svc.Request(ctx, w.org, w.owner)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Request(ctx, w.org, w.owner); !errors.Is(err, ErrExportInProgress) {
		t.Fatalf("second request err = %v", err)
	}
	if _, err := w.svc.Download(ctx, w.org, w.owner, e.ID); !errors.Is(err, ErrExportNotFound) {
		t.Fatalf("download before ready err = %v", err)
	}
	runExport(t, w, e)

	if _, err := w.svc.Download(ctx, w.otherOrg, w.owner, e.ID); !errors.Is(err, ErrExportNotFound) {
		t.Fatalf("other org download err = %v", err)
	}
	data, err := w.svc.Download(ctx, w.org, w.owner, e.ID)
	if err != nil || len(readZip(t, data)) == 0 {
		t.Fatalf("download: %v", err)
	}
	var audited int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE org_id = $1 AND action IN ($2, $3)`,
		w.org, auditExportRequested, auditExportDownloaded).Scan(&audited); err != nil || audited != 2 {
		t.Fatalf("audit rows = %d, err %v", audited, err)
	}

	if _, err := w.pool.Exec(ctx, `UPDATE org_data_exports SET expires_at = now() - interval '1 minute' WHERE id = $1`, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Download(ctx, w.org, w.owner, e.ID); !errors.Is(err, ErrExportNotFound) {
		t.Fatalf("expired download err = %v", err)
	}
	// Housekeeping then removes the file and marks the row expired; a second run is a no-op.
	h := NewHousekeepingHandler(w.pool, w.store)
	for range 2 {
		if err := h.Handle(ctx, jobs.Job{}); err != nil {
			t.Fatal(err)
		}
	}
	var status string
	if err := w.pool.QueryRow(ctx, `SELECT status FROM org_data_exports WHERE id = $1`, e.ID).Scan(&status); err != nil || status != exportStatusExpired || len(w.store.objects) != 0 {
		t.Fatalf("status=%s objects=%d err=%v", status, len(w.store.objects), err)
	}
	if _, err := w.svc.Request(ctx, w.org, w.owner); err != nil {
		t.Fatalf("new request after expiry: %v", err)
	}
}

// Retention removes only the setting org's old events, keeps attempt results, and a re-run finds nothing more.
func TestRetentionPurgesOnlyThatOrgsOldHistory(t *testing.T) {
	w := seed(t)
	ctx := context.Background()
	if err := w.svc.SetRetention(ctx, w.org, w.owner, Retention{HistoryDays: ptr(30)}); err != nil {
		t.Fatal(err)
	}
	h := NewHousekeepingHandler(w.pool, w.store)
	for range 2 {
		if err := h.Handle(ctx, jobs.Job{}); err != nil {
			t.Fatal(err)
		}
	}
	count := func(q string, org string) int {
		var n int
		if err := w.pool.QueryRow(ctx, q, org).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const xp = `SELECT count(*) FROM xp_events WHERE org_id = $1`
	const ev = `SELECT count(*) FROM attempt_events ae JOIN assessment_attempts a ON a.id = ae.attempt_id WHERE a.org_id = $1`
	const res = `SELECT count(*) FROM assessment_attempts WHERE org_id = $1`
	if got := [3]int{count(xp, w.org), count(ev, w.org), count(res, w.org)}; got != [3]int{1, 1, 1} {
		t.Errorf("org A xp/events/results = %v, want [1 1 1]", got)
	}
	if got := [3]int{count(xp, w.otherOrg), count(ev, w.otherOrg), count(res, w.otherOrg)}; got != [3]int{2, 2, 1} {
		t.Errorf("org B untouched = %v, want [2 2 1]", got)
	}
}

func TestSetRetentionValidatesAndAudits(t *testing.T) {
	w := seed(t)
	ctx := context.Background()
	if err := w.svc.SetRetention(ctx, w.org, w.owner, Retention{HistoryDays: ptr(5)}); !errors.Is(err, ErrInvalidRetention) {
		t.Fatalf("err = %v", err)
	}
	if err := w.svc.SetRetention(ctx, w.org, w.owner, Retention{HistoryDays: ptr(365)}); err != nil {
		t.Fatal(err)
	}
	if err := w.svc.SetRetention(ctx, w.org, w.owner, Retention{}); err != nil {
		t.Fatal(err)
	}
	got, err := w.svc.Retention(ctx, w.org)
	if err != nil || got.HistoryDays != nil {
		t.Fatalf("retention = %+v, err %v", got, err)
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE org_id = $1 AND action = $2`, w.org, auditRetentionUpdated).Scan(&n); err != nil || n != 2 {
		t.Fatalf("audit rows = %d, err %v", n, err)
	}
}

func ptr(n int) *int { return &n }
