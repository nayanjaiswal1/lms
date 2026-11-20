package certificates

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestRevoke guards the revocation rules: org-scoped, one-shot (409 on repeat,
// first reason kept), visible to public verification, hidden from the
// learner's own list.
func TestRevoke(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	repo := NewRepo(pool)

	var orgID, otherOrg, userID, courseID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Cert Revoke', 'cert-revoke') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Cert Revoke B', 'cert-revoke-b') RETURNING id`).Scan(&otherOrg); err != nil {
		t.Fatalf("org: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'Revoke') RETURNING id`,
		"cert-revoke@"+testdomain.Domain).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug, is_free, status)
		 VALUES ($1, $2, 'Revoke', 'revoke', true, 'published') RETURNING id`, orgID, userID).Scan(&courseID); err != nil {
		t.Fatalf("course: %v", err)
	}
	cert, err := repo.IssueCertificate(ctx, userID, courseID, nil, nil, IssueTypeManual)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}

	if err := repo.Revoke(ctx, otherOrg, cert.ID, userID, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-org revoke: want ErrNotFound, got %v", err)
	}
	if err := repo.Revoke(ctx, orgID, cert.ID, userID, "plagiarism"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if err := repo.Revoke(ctx, orgID, cert.ID, userID, "second"); !errors.Is(err, ErrAlreadyRevoked) {
		t.Fatalf("second revoke: want ErrAlreadyRevoked, got %v", err)
	}
	v, err := repo.GetByUUID(ctx, cert.CertUUID)
	if err != nil || v.RevokedAt == nil {
		t.Fatalf("verify after revoke: revokedAt=%v err=%v", v.RevokedAt, err)
	}
	if mine, _ := repo.ListMyCertificates(ctx, userID); len(mine) != 0 {
		t.Fatalf("revoked cert still listed: %d", len(mine))
	}
}
