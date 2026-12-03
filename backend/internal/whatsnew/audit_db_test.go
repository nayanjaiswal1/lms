package whatsnew

import (
	"context"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestEntryWritesAreAudited(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(NewRepo(pool))

	var admin string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'wn') RETURNING id`, "wn@"+testdomain.Domain).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	e := Entry{Title: "t", Description: "d", Icon: "sparkles", CTALabel: "Go", CTAHref: "/diary", CreatedBy: &admin}
	created, err := svc.Create(ctx, e)
	if err != nil {
		t.Fatal(err)
	}
	e.Title = "t2"
	if _, err := svc.Update(ctx, created.ID, e, admin); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, created.ID, admin); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, created.ID, admin); err != ErrNotFound { // already gone: not audited again
		t.Fatalf("repeat delete: %v", err)
	}
	want := []string{
		"whats_new.created whats_new:" + created.ID,
		"whats_new.updated whats_new:" + created.ID,
		"whats_new.deleted whats_new:" + created.ID,
	}
	if got := auditassert.Rows(t, pool, admin); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}
