package gitlab

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/db"
	"github.com/mindforge/backend/internal/groups"
)

const assignmentColumns = `
	id, org_id, group_id,
	(SELECT g.name FROM groups g WHERE g.id = project_assignments.group_id), course_id, lab_id, title, slug, description,
	template_project_id, template_project_path, gitlab_group_id, gitlab_group_path,
	installation_id, visibility, required_approvals, protect_default_branch, default_branch,
	starts_at, due_at, status, created_by, created_at, updated_at`

func scanAssignment(row pgx.Row) (*ProjectAssignment, error) {
	var a ProjectAssignment
	err := row.Scan(
		&a.ID, &a.OrgID, &a.GroupID, &a.GroupName, &a.CourseID, &a.LabID, &a.Title, &a.Slug, &a.Description,
		&a.TemplateProjectID, &a.TemplateProjectPath, &a.GitlabGroupID, &a.GitlabGroupPath,
		&a.InstallationID, &a.Visibility, &a.RequiredApprovals, &a.ProtectDefaultBranch, &a.DefaultBranch,
		&a.StartsAt, &a.DueAt, &a.Status, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: scan assignment: %w", err)
	}
	return &a, nil
}

func (r *Repo) CreateAssignment(ctx context.Context, a ProjectAssignment) (*ProjectAssignment, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO project_assignments
			(org_id, group_id, course_id, lab_id, title, slug, description,
			 template_project_id, template_project_path, installation_id, visibility,
			 required_approvals, protect_default_branch, default_branch,
			 starts_at, due_at, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		 RETURNING `+assignmentColumns,
		a.OrgID, a.GroupID, a.CourseID, a.LabID, a.Title, a.Slug, a.Description,
		a.TemplateProjectID, a.TemplateProjectPath, a.InstallationID, a.Visibility,
		a.RequiredApprovals, a.ProtectDefaultBranch, a.DefaultBranch,
		a.StartsAt, a.DueAt, a.CreatedBy,
	)
	assignment, err := scanAssignment(row)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("gitlab: create assignment: %w", err)
	}
	return assignment, nil
}

func (r *Repo) GetAssignment(ctx context.Context, orgID, id string) (*ProjectAssignment, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+assignmentColumns+` FROM project_assignments WHERE id = $1 AND org_id = $2`, id, orgID)
	return scanAssignment(row)
}

func (r *Repo) GetAssignmentByID(ctx context.Context, id string) (*ProjectAssignment, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+assignmentColumns+` FROM project_assignments WHERE id = $1`, id)
	return scanAssignment(row)
}

type AssignmentScope struct {
	RootGroupID *string
	Scoped      bool
	GroupIDs    []string
}

func (r *Repo) ListAssignments(ctx context.Context, orgID string, scope AssignmentScope) ([]ProjectAssignment, error) {
	rows, err := r.pool.Query(ctx,
		`WITH RECURSIVE `+groups.SubtreeCTE("sub", "$2::uuid")+`
		 SELECT `+assignmentColumns+` FROM project_assignments
		 WHERE org_id = $1
		   AND ($2::uuid IS NULL OR group_id IN (SELECT id FROM sub))
		   AND (NOT $3 OR group_id::text = ANY($4::text[]))
		 ORDER BY created_at DESC`,
		orgID, scope.RootGroupID, scope.Scoped, scope.GroupIDs,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list assignments: %w", err)
	}
	defer rows.Close()

	out := []ProjectAssignment{}
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListAssignments: %w", err)
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (r *Repo) UpdateAssignment(ctx context.Context, orgID, id string, p AssignmentPatch) (*ProjectAssignment, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE project_assignments SET
			title = COALESCE($3, title),
			description = COALESCE($4, description),
			visibility = COALESCE($5, visibility),
			required_approvals = COALESCE($6, required_approvals),
			protect_default_branch = COALESCE($7, protect_default_branch),
			default_branch = COALESCE($8, default_branch),
			starts_at = COALESCE($9, starts_at),
			due_at = COALESCE($10, due_at),
			updated_at = now()
		 WHERE id = $1 AND org_id = $2
		 RETURNING `+assignmentColumns,
		id, orgID, p.Title, p.Description, p.Visibility, p.RequiredApprovals,
		p.ProtectDefaultBranch, p.DefaultBranch, p.StartsAt, p.DueAt,
	)
	a, err := scanAssignment(row)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: update assignment: %w", err)
	}
	return a, nil
}

func (r *Repo) DeleteAssignment(ctx context.Context, orgID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM project_assignments WHERE id = $1 AND org_id = $2 AND status = 'draft'
		   AND NOT EXISTS (SELECT 1 FROM workspace_projects WHERE assignment_id = $1)`,
		id, orgID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: delete assignment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM project_assignments WHERE id = $1 AND org_id = $2)`, id, orgID).Scan(&exists); err != nil {
			return fmt.Errorf("gitlab.DeleteAssignment: check exists: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		return ErrConflict
	}
	return nil
}

func (r *Repo) SetAssignmentStatus(ctx context.Context, orgID, id, from, to string) (*ProjectAssignment, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE project_assignments SET status = $4, updated_at = now()
		 WHERE id = $1 AND org_id = $2 AND status = $3
		 RETURNING `+assignmentColumns,
		id, orgID, from, to,
	)
	a, err := scanAssignment(row)
	if err == nil {
		return a, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	if _, getErr := r.GetAssignment(ctx, orgID, id); getErr != nil {
		return nil, getErr
	}
	return nil, ErrConflict
}

func (r *Repo) SetAssignmentTemplateID(ctx context.Context, assignmentID string, templateProjectID int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_assignments SET template_project_id = $2, updated_at = now() WHERE id = $1`,
		assignmentID, templateProjectID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: set assignment template id: %w", err)
	}
	return nil
}

func (r *Repo) SetAssignmentInstallation(ctx context.Context, orgID, id string, installationID *string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE project_assignments SET installation_id = $3, updated_at = now() WHERE id = $1 AND org_id = $2`,
		id, orgID, installationID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: set assignment installation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) SetAssignmentGroup(ctx context.Context, assignmentID string, groupID int64, groupPath string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_assignments SET gitlab_group_id = $2, gitlab_group_path = $3, updated_at = now() WHERE id = $1`,
		assignmentID, groupID, groupPath,
	)
	if err != nil {
		return fmt.Errorf("gitlab: set assignment group: %w", err)
	}
	return nil
}

const teamColumns = `
	id, org_id, assignment_id, name, slug, gitlab_project_id, gitlab_project_path,
	gitlab_web_url, gitlab_hook_id, pages_url, provision_status, provision_error,
	provisioned_at, created_by, created_at, updated_at`

func scanTeam(row pgx.Row) (*ProjectTeam, error) {
	var t ProjectTeam
	err := row.Scan(
		&t.ID, &t.OrgID, &t.AssignmentID, &t.Name, &t.Slug, &t.GitlabProjectID, &t.GitlabProjectPath,
		&t.GitlabWebURL, &t.GitlabHookID, &t.PagesURL, &t.ProvisionStatus, &t.ProvisionError,
		&t.ProvisionedAt, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: scan team: %w", err)
	}
	return &t, nil
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repo) CreateTeam(ctx context.Context, t ProjectTeam) (*ProjectTeam, error) {
	return createTeam(ctx, r.pool, t)
}

func createTeam(ctx context.Context, q rowQuerier, t ProjectTeam) (*ProjectTeam, error) {
	row := q.QueryRow(ctx,
		`INSERT INTO project_teams (org_id, assignment_id, name, slug, created_by)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+teamColumns,
		t.OrgID, t.AssignmentID, t.Name, t.Slug, t.CreatedBy,
	)
	team, err := scanTeam(row)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("gitlab: create team: %w", err)
	}
	return team, nil
}

func (r *Repo) GetTeam(ctx context.Context, orgID, teamID string) (*ProjectTeam, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+teamColumns+` FROM project_teams WHERE id = $1 AND org_id = $2`, teamID, orgID)
	return scanTeam(row)
}

func (r *Repo) GetTeamByID(ctx context.Context, teamID string) (*ProjectTeam, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+teamColumns+` FROM project_teams WHERE id = $1`, teamID)
	return scanTeam(row)
}

func (r *Repo) ListTeams(ctx context.Context, orgID, assignmentID string) ([]ProjectTeam, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+teamColumns+` FROM project_teams
		 WHERE org_id = $1 AND assignment_id = $2
		 ORDER BY created_at`,
		orgID, assignmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list teams: %w", err)
	}
	defer rows.Close()

	out := []ProjectTeam{}
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListTeams: %w", err)
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *Repo) ListTeamsNeedingSync(ctx context.Context) ([]ProjectTeam, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+teamColumns+` FROM project_teams t
		 WHERE t.gitlab_project_id IS NOT NULL
		   AND EXISTS (
		     SELECT 1 FROM project_team_members m
		     WHERE m.team_id = t.id AND m.sync_status <> 'synced'
		   )
		 ORDER BY t.created_at`,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list teams needing sync: %w", err)
	}
	defer rows.Close()

	out := []ProjectTeam{}
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListTeamsNeedingSync: %w", err)
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *Repo) ListTeamsByGitlabProjectID(ctx context.Context, gitlabProjectID int64) ([]ProjectTeam, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+teamColumns+` FROM project_teams WHERE gitlab_project_id = $1 ORDER BY created_at, id`, gitlabProjectID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list teams by project id: %w", err)
	}
	defer rows.Close()
	var out []ProjectTeam
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListTeamsByGitlabProjectID: %w", err)
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *Repo) GetTeamByOrgGitlabProjectID(ctx context.Context, orgID string, gitlabProjectID int64) (*ProjectTeam, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+teamColumns+` FROM project_teams WHERE org_id = $1 AND gitlab_project_id = $2`, orgID, gitlabProjectID)
	return scanTeam(row)
}

func (r *Repo) SetTeamHookID(ctx context.Context, teamID string, hookID int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_teams SET gitlab_hook_id = $2, updated_at = now() WHERE id = $1`,
		teamID, hookID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: set team hook id: %w", err)
	}
	return nil
}

func (r *Repo) ListTeamsNeedingPoll(ctx context.Context, staleThreshold time.Duration) ([]ProjectTeam, error) {
	staleInterval := fmt.Sprintf("%d seconds", int(staleThreshold.Seconds()))
	rows, err := r.pool.Query(ctx,
		`SELECT t.id, t.org_id, t.assignment_id, t.name, t.slug, t.gitlab_project_id, t.gitlab_project_path,
		        t.gitlab_web_url, t.gitlab_hook_id, t.pages_url, t.provision_status, t.provision_error,
		        t.provisioned_at, t.created_by, t.created_at, t.updated_at
		 FROM project_teams t
		 JOIN gitlab_installations i ON i.org_id = t.org_id
		 WHERE t.gitlab_project_id IS NOT NULL
		   AND (
		     i.webhook_mode = 'poll'
		     OR NOT EXISTS (
		       SELECT 1 FROM gitlab_webhook_events e
		       WHERE e.project_id = t.gitlab_project_id AND e.received_at > now() - $1::interval
		     )
		   )
		 ORDER BY t.created_at`,
		staleInterval,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list teams needing poll: %w", err)
	}
	defer rows.Close()

	out := []ProjectTeam{}
	for rows.Next() {
		t, err := scanTeam(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListTeamsNeedingPoll: %w", err)
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *Repo) DeleteTeam(ctx context.Context, orgID, teamID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM project_teams WHERE id = $1 AND org_id = $2`, teamID, orgID)
	if err != nil {
		return fmt.Errorf("gitlab: delete team: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) SetTeamProvisionStatus(ctx context.Context, teamID, status string, provisionError *string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_teams SET provision_status = $2, provision_error = $3, updated_at = now() WHERE id = $1`,
		teamID, status, provisionError,
	)
	if err != nil {
		return fmt.Errorf("gitlab: set team provision status: %w", err)
	}
	return nil
}

func (r *Repo) SetTeamForkResult(ctx context.Context, teamID string, gitlabProjectID int64, path, webURL string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_teams SET gitlab_project_id = $2, gitlab_project_path = $3, gitlab_web_url = $4, updated_at = now() WHERE id = $1`,
		teamID, gitlabProjectID, path, webURL,
	)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return ErrConflict
		}
		return fmt.Errorf("gitlab: set team fork result: %w", err)
	}
	return nil
}

func (r *Repo) UpdateTeamPagesURL(ctx context.Context, teamID, pagesURL string) error {
	_, err := r.pool.Exec(ctx, `UPDATE project_teams SET pages_url = $2, updated_at = now() WHERE id = $1`, teamID, pagesURL)
	if err != nil {
		return fmt.Errorf("gitlab: update team pages url: %w", err)
	}
	return nil
}

func (r *Repo) MarkTeamReady(ctx context.Context, teamID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_teams SET provision_status = 'ready', provision_error = NULL, provisioned_at = now(), updated_at = now() WHERE id = $1`,
		teamID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: mark team ready: %w", err)
	}
	return nil
}

const memberColumns = `
	team_id, user_id, assignment_id, role, gitlab_access_level,
	sync_status, sync_error, synced_at, added_by, added_at`

func scanMember(row pgx.Row) (*ProjectTeamMember, error) {
	var m ProjectTeamMember
	err := row.Scan(
		&m.TeamID, &m.UserID, &m.AssignmentID, &m.Role, &m.GitlabAccessLevel,
		&m.SyncStatus, &m.SyncError, &m.SyncedAt, &m.AddedBy, &m.AddedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: scan team member: %w", err)
	}
	return &m, nil
}

func (r *Repo) AddTeamMember(ctx context.Context, m ProjectTeamMember) (*ProjectTeamMember, error) {
	return addTeamMember(ctx, r.pool, m)
}

func addTeamMember(ctx context.Context, q rowQuerier, m ProjectTeamMember) (*ProjectTeamMember, error) {
	row := q.QueryRow(ctx,
		`INSERT INTO project_team_members (team_id, user_id, assignment_id, role, gitlab_access_level, added_by)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+memberColumns,
		m.TeamID, m.UserID, m.AssignmentID, m.Role, m.GitlabAccessLevel, m.AddedBy,
	)
	member, err := scanMember(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "project_team_members_assignment_user_key" {
				return nil, ErrAlreadyOnTeam
			}
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("gitlab: add team member: %w", err)
	}
	return member, nil
}

func (r *Repo) GetTeamMember(ctx context.Context, teamID, userID string) (*ProjectTeamMember, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+memberColumns+` FROM project_team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	return scanMember(row)
}

func (r *Repo) ListTeamMembers(ctx context.Context, teamID string) ([]ProjectTeamMember, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.team_id, m.user_id, m.assignment_id, m.role, m.gitlab_access_level,
		        m.sync_status, m.sync_error, m.synced_at, m.added_by, m.added_at,
		        u.name, u.email
		 FROM project_team_members m
		 JOIN users u ON u.id = m.user_id
		 WHERE m.team_id = $1
		 ORDER BY m.added_at`,
		teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list team members: %w", err)
	}
	defer rows.Close()

	out := []ProjectTeamMember{}
	for rows.Next() {
		var m ProjectTeamMember
		if err := rows.Scan(
			&m.TeamID, &m.UserID, &m.AssignmentID, &m.Role, &m.GitlabAccessLevel,
			&m.SyncStatus, &m.SyncError, &m.SyncedAt, &m.AddedBy, &m.AddedAt,
			&m.Name, &m.Email,
		); err != nil {
			return nil, fmt.Errorf("gitlab: scan team member: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repo) ListMembersNeedingSync(ctx context.Context, teamID string) ([]ProjectTeamMember, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+memberColumns+` FROM project_team_members WHERE team_id = $1 AND sync_status IN ('pending', 'failed')`,
		teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list members needing sync: %w", err)
	}
	defer rows.Close()

	out := []ProjectTeamMember{}
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListMembersNeedingSync: %w", err)
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *Repo) ListMembersRemoving(ctx context.Context, teamID string) ([]ProjectTeamMember, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+memberColumns+` FROM project_team_members WHERE team_id = $1 AND sync_status = 'removing'`,
		teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list members removing: %w", err)
	}
	defer rows.Close()

	out := []ProjectTeamMember{}
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListMembersRemoving: %w", err)
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *Repo) MarkMemberRemoving(ctx context.Context, teamID, userID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE project_team_members SET sync_status = 'removing', sync_error = NULL WHERE team_id = $1 AND user_id = $2`,
		teamID, userID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: mark member removing: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) UpdateMemberSyncResult(ctx context.Context, teamID, userID, status string, syncErr *string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_team_members
		 SET sync_status = $3, sync_error = $4,
		     synced_at = CASE WHEN $3 = 'synced' THEN now() ELSE synced_at END
		 WHERE team_id = $1 AND user_id = $2`,
		teamID, userID, status, syncErr,
	)
	if err != nil {
		return fmt.Errorf("gitlab: update member sync result: %w", err)
	}
	return nil
}

func (r *Repo) DeleteTeamMember(ctx context.Context, teamID, userID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM project_team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	if err != nil {
		return fmt.Errorf("gitlab: delete team member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) CreateTeamWithMembers(ctx context.Context, t ProjectTeam, members []ProjectTeamMember) (*ProjectTeam, error) {
	var team *ProjectTeam
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var err error
		team, err = CreateTeamWithMembersTx(ctx, tx, t, members)
		return err
	})
	if err != nil {
		return nil, err
	}
	return team, nil
}

func CreateTeamWithMembersTx(ctx context.Context, tx pgx.Tx, t ProjectTeam, members []ProjectTeamMember) (*ProjectTeam, error) {
	team, err := createTeam(ctx, tx, t)
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		m.TeamID = team.ID
		m.AssignmentID = team.AssignmentID
		if _, err := addTeamMember(ctx, tx, m); err != nil {
			return nil, fmt.Errorf("member %s: %w", m.UserID, err)
		}
	}
	return team, nil
}
