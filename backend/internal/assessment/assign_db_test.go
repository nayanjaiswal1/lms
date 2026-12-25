package assessment

import (
	"context"
	"errors"
	"testing"
)

func TestAssignToOnePersonStaysInsideTheOrg(t *testing.T) {
	repo, orgID := seedGroupOrg(t)
	ctx := context.Background()
	author := seedUser(t, repo.pool, orgID)
	student := seedUser(t, repo.pool, orgID)
	var assessmentID, outsider string
	if err := repo.pool.QueryRow(ctx, `INSERT INTO assessments (org_id, title, slug, created_by) VALUES ($1, 'Entry test', 'entry-test', $2) RETURNING id`, orgID, author).Scan(&assessmentID); err != nil {
		t.Fatal(err)
	}
	if err := repo.pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('outsider-' || gen_random_uuid() || '@example.test', 'Outsider') RETURNING id`).Scan(&outsider); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateAssignments(ctx, orgID, assessmentID, AssigneeUser, []string{student}, author, nil); err != nil {
		t.Fatalf("assign to a student: %v", err)
	}
	if _, err := repo.CreateAssignments(ctx, orgID, assessmentID, AssigneeUser, []string{outsider}, author, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("someone outside the org was assigned: %v", err)
	}
}
