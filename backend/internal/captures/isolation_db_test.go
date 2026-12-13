package captures

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestCaptures_OtherUserCannotReadOrModify(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userA, userB string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('ca@`+testdomain.Domain+`', 'A') RETURNING id`).Scan(&userA); err != nil {
		t.Fatalf("seed user A: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('cb@`+testdomain.Domain+`', 'B') RETURNING id`).Scan(&userB); err != nil {
		t.Fatalf("seed user B: %v", err)
	}
	c, err := repo.CreateLinkCapture(ctx, userA, "https://example.com/a")
	if err != nil {
		t.Fatalf("create capture: %v", err)
	}

	if _, err := repo.GetCapture(ctx, userB, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetCapture as B: err=%v, want ErrNotFound", err)
	}
	if got, err := repo.ListCaptures(ctx, userB, ListFilter{Limit: 50}); err != nil || len(got) != 0 {
		t.Fatalf("ListCaptures as B = %d err=%v, want 0", len(got), err)
	}
	if err := repo.Dismiss(ctx, userB, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Dismiss as B: err=%v, want ErrNotFound", err)
	}

	got, err := repo.GetCapture(ctx, userA, c.ID)
	if err != nil || got.Status != StatusPending {
		t.Fatalf("A's capture = %+v err=%v, want status %s untouched", got, err, StatusPending)
	}
}

func TestCaptures_LinkPromotedToJournalEntry(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID, journalID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('cp@`+testdomain.Domain+`', 'P') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO concept_sections (user_id, kind, source, subject, concept_key, title, body, fingerprint, entry_date) VALUES ($1, 'session', 'journal', 'go', 'general', 't', 'c', 'j:t', CURRENT_DATE) RETURNING id`,
		userID,
	).Scan(&journalID); err != nil {
		t.Fatalf("seed journal entry: %v", err)
	}
	c, err := repo.CreateLinkCapture(ctx, userID, "https://example.com/p")
	if err != nil {
		t.Fatalf("create capture: %v", err)
	}

	if err := repo.LinkPromoted(ctx, userID, c.ID, journalID, ""); err != nil {
		t.Fatalf("LinkPromoted: %v", err)
	}
	got, err := repo.GetCapture(ctx, userID, c.ID)
	if err != nil {
		t.Fatalf("GetCapture: %v", err)
	}
	if got.Status != StatusPromoted {
		t.Fatalf("status = %s, want %s", got.Status, StatusPromoted)
	}
	if got.JournalEntryID == nil || *got.JournalEntryID != journalID {
		t.Fatalf("journal_entry_id = %v, want %s", got.JournalEntryID, journalID)
	}
	if got.SRSCardID != nil {
		t.Fatalf("srs_card_id = %v, want nil", got.SRSCardID)
	}
}

func TestCaptures_StoredBytesCountsLiveBlobsPerUser(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userA, userB string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('qa@`+testdomain.Domain+`', 'A') RETURNING id`).Scan(&userA); err != nil {
		t.Fatalf("seed user A: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('qb@`+testdomain.Domain+`', 'B') RETURNING id`).Scan(&userB); err != nil {
		t.Fatalf("seed user B: %v", err)
	}
	first, err := repo.CreateUploadCapture(ctx, userA, TypeImage, "captures/a/1", 100)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	if _, err := repo.CreateUploadCapture(ctx, userA, TypePDF, "captures/a/2", 50); err != nil {
		t.Fatalf("create second: %v", err)
	}
	if _, err := repo.CreateUploadCapture(ctx, userB, TypeImage, "captures/b/1", 999); err != nil {
		t.Fatalf("create B: %v", err)
	}

	if got, err := repo.StoredBytes(ctx, userA); err != nil || got != 150 {
		t.Fatalf("StoredBytes(A) = %d err=%v, want 150", got, err)
	}
	if err := repo.Dismiss(ctx, userA, first.ID); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	if got, err := repo.StoredBytes(ctx, userA); err != nil || got != 50 {
		t.Fatalf("StoredBytes(A) after dismiss = %d err=%v, want 50", got, err)
	}
}
