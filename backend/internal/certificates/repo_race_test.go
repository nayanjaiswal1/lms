package certificates

import (
	"context"
	"sync"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestIssueCertificate_ConcurrentIssuesOnce(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	repo := NewRepo(pool)

	var orgID, userID, courseID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Cert Race', 'cert-race') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Cert Race') RETURNING id`,
		"cert-race@"+testdomain.Domain).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug, is_free, status)
		 VALUES ($1, $2, 'Race', 'race', true, 'published') RETURNING id`, orgID, userID).Scan(&courseID); err != nil {
		t.Fatalf("course: %v", err)
	}

	const n = 16
	ids := make([]string, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			c, err := repo.IssueCertificate(ctx, userID, courseID, nil, nil, IssueTypeThreshold)
			ids[i], errs[i] = c.ID, err
		}(i)
	}
	close(start)
	wg.Wait()

	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("issue %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("caller %d got cert %s, caller 0 got %s", i, ids[i], ids[0])
		}
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM certificates WHERE user_id=$1 AND course_id=$2`, userID, courseID).Scan(&rows); err != nil {
		t.Fatalf("count: %v", err)
	}
	if rows != 1 {
		t.Fatalf("want 1 certificate row, got %d", rows)
	}
	var logged int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM audit_logs WHERE org_id=$1 AND action='certificate.issued' AND target_id=$2 AND after_state->>'certificate_id'=$3`,
		orgID, userID, ids[0]).Scan(&logged); err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if logged != 1 {
		t.Fatalf("want 1 certificate.issued audit row, got %d", logged)
	}
}
