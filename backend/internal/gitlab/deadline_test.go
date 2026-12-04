package gitlab

import (
	"context"
	"github.com/mindforge/backend/internal/testdomain"
	"testing"
	"time"
)

func TestFlagLateCommits_MarksLateAfterSnapshot(t *testing.T) {
	pool := testPool(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	orgID := seedTeamTestOrg(t, pool)
	instructorID := seedTeamTestUser(t, pool)
	groupID := seedTeamTestGroup(t, pool, orgID, instructorID)

	assignment, err := repo.CreateAssignment(ctx, ProjectAssignment{
		OrgID: orgID, GroupID: &groupID, Title: "Deadline Snapshot Test Assignment", Slug: "deadline-snapshot-test-assignment",
		Visibility: VisibilityPrivate, RequiredApprovals: 1, ProtectDefaultBranch: true,
		DefaultBranch: "main", CreatedBy: instructorID,
	})
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM project_assignments WHERE id = $1`, assignment.ID) //nolint:errcheck
	})

	team, err := repo.CreateTeam(ctx, ProjectTeam{
		OrgID: orgID, AssignmentID: assignment.ID, Name: "Deadline Snapshot Test Team", Slug: "deadline-snapshot-test-team", CreatedBy: &instructorID,
	})
	if err != nil {
		t.Fatalf("create team: %v", err)
	}
	gitlabProjectID := nextTestProjectID()
	if err := repo.SetTeamForkResult(ctx, team.ID, gitlabProjectID, "deadline-test-group/deadline-test-team", "https://gitlab."+testdomain.Domain+"/deadline-test-group/deadline-test-team"); err != nil {
		t.Fatalf("set team fork result: %v", err)
	}

	dueAt := time.Now().Add(-2 * time.Hour)
	cp, err := repo.CreateCheckpoint(ctx, ProjectCheckpoint{
		OrgID: orgID, AssignmentID: assignment.ID, Title: "Checkpoint 1", Position: 1, Kind: CheckpointKindMilestone,
		DueAt: &dueAt, Weight: 100, RequiresMR: true, RequiresCIPass: false,
	})
	if err != nil {
		t.Fatalf("create checkpoint: %v", err)
	}

	due, err := repo.ListDueCheckpointsNeedingSnapshot(ctx)
	if err != nil {
		t.Fatalf("list due checkpoints needing snapshot: %v", err)
	}
	found := false
	for _, d := range due {
		if d.TeamID == team.ID && d.CheckpointID == cp.ID {
			found = true
			if d.GitlabProjectID != gitlabProjectID {
				t.Fatalf("expected gitlab_project_id %d, got %d", gitlabProjectID, d.GitlabProjectID)
			}
			if d.DefaultBranch != "main" {
				t.Fatalf("expected default_branch 'main', got %q", d.DefaultBranch)
			}
		}
	}
	if !found {
		t.Fatalf("expected ListDueCheckpointsNeedingSnapshot to surface team %s / checkpoint %s", team.ID, cp.ID)
	}

	snapshotSHA := "abc123deadbeef"
	if err := repo.SnapshotTeamCheckpoint(ctx, orgID, team.ID, cp.ID, snapshotSHA); err != nil {
		t.Fatalf("snapshot team checkpoint: %v", err)
	}

	due, err = repo.ListDueCheckpointsNeedingSnapshot(ctx)
	if err != nil {
		t.Fatalf("list due checkpoints needing snapshot (after snapshot): %v", err)
	}
	for _, d := range due {
		if d.TeamID == team.ID && d.CheckpointID == cp.ID {
			t.Fatalf("expected team %s / checkpoint %s to no longer need a snapshot", team.ID, cp.ID)
		}
	}

	ptc, err := repo.GetTeamCheckpoint(ctx, team.ID, cp.ID)
	if err != nil {
		t.Fatalf("get team checkpoint: %v", err)
	}
	if ptc.SnapshotSHA == nil || *ptc.SnapshotSHA != snapshotSHA {
		t.Fatalf("expected snapshot_sha %q, got %v", snapshotSHA, ptc.SnapshotSHA)
	}
	if ptc.SnapshotAt == nil {
		t.Fatal("expected snapshot_at to be set")
	}
	if ptc.IsLate {
		t.Fatal("expected is_late to still be false before any commit lands after the snapshot")
	}

	afterSnapshot := ptc.SnapshotAt.Add(5 * time.Minute)
	if err := repo.FlagLateCommits(ctx, team.ID, afterSnapshot); err != nil {
		t.Fatalf("flag late commits: %v", err)
	}

	ptc, err = repo.GetTeamCheckpoint(ctx, team.ID, cp.ID)
	if err != nil {
		t.Fatalf("get team checkpoint (after late commit): %v", err)
	}
	if !ptc.IsLate {
		t.Fatal("expected is_late to be true after a commit landed past the snapshot")
	}
	if ptc.LateCommitCount != 1 {
		t.Fatalf("expected late_commit_count 1, got %d", ptc.LateCommitCount)
	}

	if err := repo.FlagLateCommits(ctx, team.ID, afterSnapshot.Add(time.Minute)); err != nil {
		t.Fatalf("flag late commits (second commit): %v", err)
	}
	ptc, err = repo.GetTeamCheckpoint(ctx, team.ID, cp.ID)
	if err != nil {
		t.Fatalf("get team checkpoint (after second late commit): %v", err)
	}
	if ptc.LateCommitCount != 2 {
		t.Fatalf("expected late_commit_count 2 after a second late commit, got %d", ptc.LateCommitCount)
	}

	beforeSnapshot := ptc.SnapshotAt.Add(-time.Hour)
	if err := repo.FlagLateCommits(ctx, team.ID, beforeSnapshot); err != nil {
		t.Fatalf("flag late commits (before snapshot): %v", err)
	}
	ptc, err = repo.GetTeamCheckpoint(ctx, team.ID, cp.ID)
	if err != nil {
		t.Fatalf("get team checkpoint (after before-snapshot commit): %v", err)
	}
	if ptc.LateCommitCount != 2 {
		t.Fatalf("expected late_commit_count to remain 2 after a pre-snapshot commit, got %d", ptc.LateCommitCount)
	}
}
