package privacy

import (
	"context"
	"github.com/mindforge/backend/internal/testdomain"
	"io"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

type fakeStore struct{ deleted []string }

func (f *fakeStore) Upload(context.Context, string, string, io.Reader, int64) (string, error) {
	return "", nil
}
func (f *fakeStore) Download(context.Context, string) ([]byte, error) { return nil, nil }
func (f *fakeStore) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}
func (f *fakeStore) PresignedPost(context.Context, string, string, int64) (string, map[string]string, error) {
	return "", nil, nil
}
func (f *fakeStore) PresignedGetURL(context.Context, string, time.Duration) (string, error) {
	return "", nil
}

func TestErasure_RemovesPersonalContentKeepsRetained(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	store := &fakeStore{}
	repo := NewRepo(pool, store)

	var userID, orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('erase@`+testdomain.Domain+`', 'Erase Me') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('erase-org', 'Erase Org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	for _, q := range []string{
		`INSERT INTO entries (user_id, entry_type, content) VALUES ($1, 'diary', 'private diary')`,
		`INSERT INTO captures (user_id, type, storage_key, status) VALUES ($1, 'image', 'captures/u/abc.png', 'ready')`,
		`INSERT INTO legal_acceptances (user_id, doc_type, version) VALUES ($1, 'terms', 'v1')`,
		`INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref) VALUES ($1, 'go', 'leaks', 'Goroutine leaks', 'go', 1)`,
		`INSERT INTO concept_attempts (user_id, concept_key, point_key, outcome, source, err_sig, occurred_at) VALUES ($1, 'go', 'leaks', 'miss', 'practice', 'forgot to cancel', now())`,
	} {
		if _, err := pool.Exec(ctx, q, userID); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, source) VALUES ($1, $2, 'mcp.tool', 'mcp')`, orgID, userID); err != nil {
		t.Fatalf("seed audit: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		WITH l AS (INSERT INTO lab_definitions (org_id, title, lab_type, environment, created_by, scope)
		           VALUES ($1, 'Lab', 'terminal', 'img:1', $2, 'standalone') RETURNING id),
		     v AS (INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) SELECT id, 1, '[]', $2 FROM l RETURNING id, lab_id),
		     s AS (INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, expires_at) SELECT lab_id, id, $2, $1, now() FROM v RETURNING id)
		INSERT INTO lab_recordings (org_id, session_id, user_id) SELECT $1, id, $2 FROM s`, orgID, userID); err != nil {
		t.Fatalf("seed recording: %v", err)
	}

	if _, err := pool.Exec(ctx, `WITH p AS (INSERT INTO subscription_prices (tier_id, billing_interval, currency, amount_cents, provider, provider_price_ref)
		VALUES ('individual_pro', 'month', 'INR', 100, 'stub', 'month_100_inr') RETURNING id)
		INSERT INTO subscriptions (user_id, price_id, provider, provider_ref, status) SELECT $1, id, 'stub', 'sub_erase', 'active' FROM p`, userID); err != nil {
		t.Fatalf("seed subscription: %v", err)
	}

	exported, err := repo.ExportData(ctx, userID)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	for _, section := range []string{"entries", "captures", "user_concept_state", "concept_attempts", "lab_recordings"} {
		if rows, _ := exported[section].([]map[string]any); len(rows) != 1 {
			t.Fatalf("export is missing section %q: %v", section, exported[section])
		}
	}

	if err := repo.AnonymizeAndDeletePII(ctx, userID); err != nil {
		t.Fatalf("erase: %v", err)
	}

	count := func(q string) int {
		var n int
		if err := pool.QueryRow(ctx, q, userID).Scan(&n); err != nil {
			t.Fatalf("count %q: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT count(*) FROM entries WHERE user_id = $1`); n != 0 {
		t.Errorf("diary rows survived erasure: %d", n)
	}
	if n := count(`SELECT count(*) FROM captures WHERE user_id = $1`); n != 0 {
		t.Errorf("capture rows survived erasure: %d", n)
	}
	for _, table := range []string{"concept_attempts", "user_concept_state"} {
		if n := count(`SELECT count(*) FROM ` + table + ` WHERE user_id = $1`); n != 0 {
			t.Errorf("%s rows survived erasure: %d", table, n)
		}
	}
	if n := count(`SELECT count(*) FROM lab_recordings WHERE user_id = $1`); n != 0 {
		t.Errorf("lab recordings survived erasure: %d", n)
	}
	var queued int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lab_recording_tombstones`).Scan(&queued); err != nil || queued != 1 {
		t.Errorf("stored recording not queued for deletion: %d, %v", queued, err)
	}
	if n := count(`SELECT count(*) FROM audit_logs WHERE source = 'mcp' AND actor_user_id = $1`); n != 0 {
		t.Errorf("mcp action log survived erasure: %d", n)
	}
	if n := count(`SELECT count(*) FROM legal_acceptances WHERE user_id = $1`); n != 1 {
		t.Errorf("retained consent record was deleted: %d", n)
	}
	if n := count(`SELECT count(*) FROM subscriptions WHERE user_id = $1 AND status = 'canceled'`); n != 1 {
		t.Errorf("subscription not kept and ended: %d", n)
	}
	if n := count(`SELECT count(*) FROM jobs WHERE handler = 'subscriptions.cancel' AND payload ->> 'ref' = 'sub_erase' AND $1::uuid IS NOT NULL`); n != 1 {
		t.Errorf("gateway cancel not queued: %d", n)
	}
	if len(store.deleted) != 1 || store.deleted[0] != "captures/u/abc.png" {
		t.Errorf("capture blob not deleted: %v", store.deleted)
	}
}

func TestReErase_ReplaysErasureAfterRestore(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool, &fakeStore{})

	seed := func(email string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Restore Test') RETURNING id`, email+"@"+testdomain.Domain).Scan(&id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO entries (user_id, entry_type, content) VALUES ($1, 'diary', 'private')`, id); err != nil {
			t.Fatalf("seed entry: %v", err)
		}
		return id
	}
	alreadyErased, resurrected := seed("already-erased"), seed("resurrected")
	if err := repo.AnonymizeAndDeletePII(ctx, alreadyErased); err != nil {
		t.Fatalf("erase: %v", err)
	}

	const absent = "00000000-0000-0000-0000-000000000001"
	n, err := repo.ReErase(ctx, []string{alreadyErased, absent, resurrected})
	if err != nil || n != 1 {
		t.Fatalf("ReErase = %d, %v; want 1, nil", n, err)
	}
	var entries int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM entries WHERE user_id = $1`, resurrected).Scan(&entries); err != nil || entries != 0 {
		t.Fatalf("resurrected diary survived: %d, %v", entries, err)
	}
	ids, err := repo.ErasedUserIDs(ctx)
	if err != nil || len(ids) != 2 {
		t.Fatalf("ErasedUserIDs = %v, %v; want both accounts", ids, err)
	}
}
