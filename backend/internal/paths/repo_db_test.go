package paths

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// TestPathVisibility pins TEN-17: a non-system path is subscribable and
// previewable only by users sharing an active org with its creator.
func TestPathVisibility(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	user := func(email string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, email).Scan(&id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		return id
	}
	org := func(slug string) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ($1, $1) RETURNING id`, slug).Scan(&id); err != nil {
			t.Fatalf("seed org: %v", err)
		}
		return id
	}
	join := func(orgID, userID string) {
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, orgID, userID); err != nil {
			t.Fatalf("seed member: %v", err)
		}
	}

	owner, mate, outsider := user("own@x.io"), user("mate@x.io"), user("out@x.io")
	orgA, orgB := org("path-org-a"), org("path-org-b")
	join(orgA, owner)
	join(orgA, mate)
	join(orgB, outsider)

	path, err := repo.CreatePath(ctx, owner, "private-path", CreatePathRequest{Name: "Private"})
	if err != nil {
		t.Fatalf("create path: %v", err)
	}

	if err := repo.Subscribe(ctx, outsider, path.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-org subscribe: want ErrNotFound, got %v", err)
	}
	if _, err := repo.GetPathPreview(ctx, outsider, path.Slug); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-org preview: want ErrNotFound, got %v", err)
	}
	if err := repo.Subscribe(ctx, mate, path.ID); err != nil {
		t.Errorf("same-org subscribe: %v", err)
	}
	if _, err := repo.GetPathPreview(ctx, mate, path.Slug); err != nil {
		t.Errorf("same-org preview: %v", err)
	}
	if err := repo.Subscribe(ctx, owner, path.ID); err != nil {
		t.Errorf("owner re-subscribe must be idempotent: %v", err)
	}

	var sysID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO paths (name, slug, is_system) VALUES ('Sys', 'sys-path', true) RETURNING id`).Scan(&sysID); err != nil {
		t.Fatalf("seed system path: %v", err)
	}
	if err := repo.Subscribe(ctx, outsider, sysID); err != nil {
		t.Errorf("system path subscribe by anyone: %v", err)
	}
}
