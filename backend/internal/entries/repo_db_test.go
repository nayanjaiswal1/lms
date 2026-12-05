package entries

import (
	"context"
	"errors"
	"github.com/mindforge/backend/internal/testdomain"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
)

func seedUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, email string) string {
	t.Helper()
	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1, 'Journal User') RETURNING id`, email,
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return userID
}

func TestCreateEntryIdempotentAndEditCollision(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	userID := seedUser(t, ctx, pool, "dedupe-user@"+testdomain.Domain)

	req := CreateEntryRequest{Category: "Backend", Subcategory: "Redis", Title: "Redis basics", Content: "Learned SET/GET."}
	first, err := repo.CreateEntry(ctx, userID, req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	req.Title, req.Content = " redis BASICS ", "learned set/get.\n"
	again, err := repo.CreateEntry(ctx, userID, req)
	if err != nil || again.ID != first.ID {
		t.Fatalf("repeat create = (%s, %v), want id %s", again.ID, err, first.ID)
	}

	other, err := repo.CreateEntry(ctx, userID, CreateEntryRequest{Category: "Backend", Subcategory: "Redis", Title: "Redis pub/sub", Content: "PUBLISH."})
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	title, content := "Redis basics", "Learned SET/GET."
	if _, err := repo.UpdateEntry(ctx, userID, other.ID, UpdateEntryRequest{Title: &title, Content: &content}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("colliding update err = %v, want ErrDuplicate", err)
	}
}
