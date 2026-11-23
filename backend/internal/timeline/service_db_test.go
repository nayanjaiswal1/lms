package timeline

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Notebook sections are knowledge data: the feed omits them while the
// knowledge_memory feature is off for the user, and shows them once it is on.
func TestGet_SectionsFollowKnowledgeFeature(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var uid, orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, "tl-gate@"+testdomain.Domain).Scan(&uid); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('tl-gate', 'TL') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`, orgID, uid); err != nil {
		t.Fatalf("seed member: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_feature_flags (org_id, feature_key, enabled, updated_by) VALUES ($1, $2, false, $3)`, orgID, knowledge.FeatureKey, uid); err != nil {
		t.Fatalf("flag off: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint)
		VALUES ($1, 's', 'c', 'gotcha', 'secret title', 'b', 'fp')`, uid); err != nil {
		t.Fatalf("seed section: %v", err)
	}

	svc := New(pool, calendar.NewService(calendar.NewRepo(pool), nil, nil), knowledge.NewService(pool))
	count := func() int {
		feed, err := svc.Get(ctx, orgID, uid, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), "")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		n := 0
		for _, it := range feed.Items {
			if it.Type == TypeSection {
				n++
			}
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("sections leaked with the feature off: %d", n)
	}
	if _, err := pool.Exec(ctx, `UPDATE org_feature_flags SET enabled = true WHERE org_id = $1`, orgID); err != nil {
		t.Fatalf("flag on: %v", err)
	}
	if n := count(); n != 1 {
		t.Fatalf("want the section with the feature on, got %d", n)
	}
}
