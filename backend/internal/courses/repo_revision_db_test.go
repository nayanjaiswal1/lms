package courses

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// The revision document is one row per course: a second save replaces the first, a missing one is ErrNotFound,
// and a course outside the org cannot be written.
func TestRevisionContentUpsertAndScope(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	org, user, course := seedCourseFixture(t, ctx, pool)

	if _, err := repo.GetRevisionContent(ctx, org, course); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty get: want ErrNotFound, got %v", err)
	}
	if _, err := repo.PutRevisionContent(ctx, org, course, user, json.RawMessage(`{"type":"doc","content":[]}`)); err != nil {
		t.Fatalf("first put: %v", err)
	}
	if _, err := repo.PutRevisionContent(ctx, org, course, user, json.RawMessage(`{"type":"doc","v":2}`)); err != nil {
		t.Fatalf("second put: %v", err)
	}
	got, err := repo.GetRevisionContent(ctx, org, course)
	if err != nil || string(got.Content) != `{"v": 2, "type": "doc"}` {
		t.Fatalf("get after replace: %s, %v", got.Content, err)
	}
	if _, err := repo.PutRevisionContent(ctx, "00000000-0000-0000-0000-000000000000", course, user, json.RawMessage(`{"type":"doc"}`)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org put: want ErrNotFound, got %v", err)
	}
}

func TestValidRevisionContent(t *testing.T) {
	if validRevisionContent(json.RawMessage(`{"type":"doc"}`)) != "" {
		t.Fatal("doc rejected")
	}
	for _, bad := range []string{`[]`, `{"type":"paragraph"}`, `nope`} {
		if validRevisionContent(json.RawMessage(bad)) == "" {
			t.Fatalf("accepted %s", bad)
		}
	}
}
