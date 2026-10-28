package workspace

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func seedProjectUser(t *testing.T, s *Service, label string) string {
	t.Helper()
	var id string
	err := s.pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("proj-%s-%d@%s", label, time.Now().UnixNano(), testdomain.Domain), "Project "+label,
	).Scan(&id)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return id
}

type projectFixture struct {
	s                               *Service
	orgID, assignmentID             string
	owner, m1, m2, outsider, mentor string
}

// newProjectFixture seeds an org with owner/m1/m2 as active members, one
// outsider user who is not in the org, and a project on a group with the given description. The group has a
// child group; m1 (in the child) and m2 are its students, mentor is its mentor.
func newProjectFixture(t *testing.T, description *string) projectFixture {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	s := &Service{repo: NewRepo(pool), pool: pool, gitlab: gitlab.NewService(pool, nil, nil, nil, nil, nil)}
	f := projectFixture{s: s}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ('Project Org', $1) RETURNING id`,
		fmt.Sprintf("proj-org-%d", time.Now().UnixNano())).Scan(&f.orgID); err != nil {
		t.Fatalf("create org: %v", err)
	}
	f.owner, f.m1, f.m2, f.outsider, f.mentor = seedProjectUser(t, s, "owner"), seedProjectUser(t, s, "m1"), seedProjectUser(t, s, "m2"), seedProjectUser(t, s, "out"), seedProjectUser(t, s, "mentor")
	for _, u := range []string{f.owner, f.m1, f.m2, f.mentor} {
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`, f.orgID, u); err != nil {
			t.Fatalf("add org member: %v", err)
		}
	}
	var groupID, childID string
	if err := pool.QueryRow(ctx, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1,'G',$2,$3) RETURNING id`,
		f.orgID, fmt.Sprintf("proj-group-%d", time.Now().UnixNano()), f.owner).Scan(&groupID); err != nil {
		t.Fatalf("create group: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO groups (org_id, parent_id, name, slug, created_by) VALUES ($1,$2,'C',$3,$4) RETURNING id`,
		f.orgID, groupID, fmt.Sprintf("proj-child-%d", time.Now().UnixNano()), f.owner).Scan(&childID); err != nil {
		t.Fatalf("create child group: %v", err)
	}
	for _, m := range []struct{ group, user, role string }{
		{childID, f.m1, "student"}, {groupID, f.m2, "student"}, {groupID, f.mentor, "mentor"},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id, role) VALUES ($1,$2,$3)`, m.group, m.user, m.role); err != nil {
			t.Fatalf("add group member: %v", err)
		}
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO project_assignments (org_id, group_id, title, slug, description, visibility, required_approvals, protect_default_branch, default_branch, created_by)
		 VALUES ($1,$2,'Project A','project-a',$4,'private',1,true,'main',$3) RETURNING id`,
		f.orgID, groupID, f.owner, description).Scan(&f.assignmentID); err != nil {
		t.Fatalf("create project: %v", err)
	}
	return f
}

// CreateAssignmentWorkspace must link the workspace to both the project and its
// new gitlab team, and roster the members on both sides.
func TestCreateAssignmentWorkspace_LinksTeamAndProjectAndRostersMembers(t *testing.T) {
	f := newProjectFixture(t, nil)
	s, pool, ctx := f.s, f.s.pool, context.Background()
	orgID, owner, m1, m2, assignmentID := f.orgID, f.owner, f.m1, f.m2, f.assignmentID

	p, err := s.CreateAssignmentWorkspace(ctx, orgID, owner, assignmentID, CreateAssignmentWorkspaceRequest{
		Title: "Team Alpha", MemberUserIDs: []string{m1, m2, m1},
	})
	if err != nil {
		t.Fatalf("CreateAssignmentWorkspace: %v", err)
	}
	if p.AssignmentID == nil || *p.AssignmentID != assignmentID {
		t.Fatalf("assignment_id = %v, want %s", p.AssignmentID, assignmentID)
	}
	if p.TeamID == nil {
		t.Fatal("team_id not set")
	}
	if len(p.Requirement) < RequirementMinLen {
		t.Fatalf("requirement too short: %d", len(p.Requirement))
	}
	var wsMembers, teamMembers int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM project_members WHERE project_id=$1 AND status='active'`, p.ID).Scan(&wsMembers); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM project_team_members WHERE team_id=$1`, *p.TeamID).Scan(&teamMembers); err != nil {
		t.Fatal(err)
	}
	if wsMembers != 3 || teamMembers != 2 {
		t.Fatalf("workspace members=%d (want 3), team members=%d (want 2)", wsMembers, teamMembers)
	}
}

func TestCreateAssignmentWorkspace_RejectsForeignOrgAndMalformedMembers(t *testing.T) {
	f := newProjectFixture(t, nil)
	ctx := context.Background()
	_, err := f.s.CreateAssignmentWorkspace(ctx, f.orgID, f.owner, f.assignmentID, CreateAssignmentWorkspaceRequest{
		Title: "Team Beta", MemberUserIDs: []string{f.outsider}})
	if !errors.Is(err, ErrNotOrgMember) {
		t.Fatalf("outsider: err = %v, want ErrNotOrgMember", err)
	}
	var fe *FieldError
	_, err = f.s.CreateAssignmentWorkspace(ctx, f.orgID, f.owner, f.assignmentID, CreateAssignmentWorkspaceRequest{
		Title: "Team Beta", MemberUserIDs: []string{"not-a-uuid"}})
	if !errors.As(err, &fe) {
		t.Fatalf("malformed id: err = %v, want FieldError", err)
	}
	var teams int
	if err := f.s.pool.QueryRow(ctx, `SELECT count(*) FROM project_teams WHERE assignment_id=$1`, f.assignmentID).Scan(&teams); err != nil || teams != 0 {
		t.Fatalf("teams after rejected creates = %d (err %v), want 0", teams, err)
	}
}

func TestCreateAssignmentWorkspace_MemberOnAnotherTeamIs409Conflict(t *testing.T) {
	f := newProjectFixture(t, nil)
	ctx := context.Background()
	if _, err := f.s.CreateAssignmentWorkspace(ctx, f.orgID, f.owner, f.assignmentID, CreateAssignmentWorkspaceRequest{
		Title: "Team One", MemberUserIDs: []string{f.m1}}); err != nil {
		t.Fatalf("first team: %v", err)
	}
	_, err := f.s.CreateAssignmentWorkspace(ctx, f.orgID, f.m2, f.assignmentID, CreateAssignmentWorkspaceRequest{
		Title: "Team Two", MemberUserIDs: []string{f.m1}})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate team member: err = %v, want ErrConflict", err)
	}
	var projects int
	if err := f.s.pool.QueryRow(ctx, `SELECT count(*) FROM workspace_projects WHERE assignment_id=$1`, f.assignmentID).Scan(&projects); err != nil || projects != 1 {
		t.Fatalf("workspaces = %d (err %v), want 1 (second create fully rolled back)", projects, err)
	}
}

func TestCreateAssignmentWorkspace_LongNonASCIIDescription(t *testing.T) {
	long := strings.Repeat("é", RequirementMaxLen)
	f := newProjectFixture(t, &long)
	p, err := f.s.CreateAssignmentWorkspace(context.Background(), f.orgID, f.owner, f.assignmentID, CreateAssignmentWorkspaceRequest{Title: "Team Gamma"})
	if err != nil {
		t.Fatalf("CreateAssignmentWorkspace: %v", err)
	}
	if len(p.Requirement) > RequirementMaxLen || !utf8.ValidString(p.Requirement) {
		t.Fatalf("requirement len=%d valid=%v", len(p.Requirement), utf8.ValidString(p.Requirement))
	}
}

func TestDeleteDraftProject_BlockedByWorkspace(t *testing.T) {
	f := newProjectFixture(t, nil)
	ctx := context.Background()
	if _, err := f.s.CreateAssignmentWorkspace(ctx, f.orgID, f.owner, f.assignmentID, CreateAssignmentWorkspaceRequest{Title: "Team Delta"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := f.s.gitlab.DeleteAssignment(ctx, f.orgID, f.assignmentID); !errors.Is(err, gitlab.ErrConflict) {
		t.Fatalf("delete err = %v, want gitlab.ErrConflict", err)
	}
}

// New team members must be students in the project group's subtree: a mentor
// of the group is rejected and nothing is created.
func TestCreateAssignmentWorkspace_RejectsNonStudentMembers(t *testing.T) {
	f := newProjectFixture(t, nil)
	ctx := context.Background()
	_, err := f.s.CreateAssignmentWorkspace(ctx, f.orgID, f.owner, f.assignmentID, CreateAssignmentWorkspaceRequest{
		Title: "Team Eps", MemberUserIDs: []string{f.mentor}})
	var fe *FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("group mentor: err = %v, want FieldError", err)
	}
	var projects int
	if err := f.s.pool.QueryRow(ctx, `SELECT count(*) FROM workspace_projects WHERE assignment_id=$1`, f.assignmentID).Scan(&projects); err != nil || projects != 0 {
		t.Fatalf("workspaces after rejected create = %d (err %v), want 0", projects, err)
	}
}
