package gitlab

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
)

const (
	jobProvisionTeam = "gitlab.provision_team"
	jobSyncMembers   = "gitlab.sync_members"
)

const provisionTeamTimeoutMS = 180000

func (s *Service) markTeamProvisionFailed(ctx context.Context, teamID string, cause error) {
	msg := cause.Error()
	if err := s.repo.SetTeamProvisionStatus(ctx, teamID, ProvisionFailed, &msg); err != nil {
		slog.ErrorContext(ctx, "gitlab: record team provision failure failed", "team_id", teamID, "error", err)
	}
}

func (s *Service) CreateAssignment(ctx context.Context, orgID, userID string, a ProjectAssignment) (*ProjectAssignment, error) {
	if err := s.validateInstallationOverride(ctx, orgID, a.InstallationID); err != nil {
		return nil, fmt.Errorf("gitlab.CreateAssignment: %w", err)
	}
	if a.GroupID != nil {
		inOrg, err := s.repo.groupInOrg(ctx, *a.GroupID, orgID)
		if err != nil {
			return nil, fmt.Errorf("gitlab.CreateAssignment: %w", err)
		}
		if !inOrg {
			return nil, ErrGroupNotFound
		}
	}
	a.OrgID = orgID
	a.CreatedBy = userID
	a.Status = AssignmentStatusDraft
	return s.repo.CreateAssignment(ctx, a)
}

func (s *Service) validateInstallationOverride(ctx context.Context, orgID string, installationID *string) error {
	if installationID == nil {
		return nil
	}
	cfg, err := s.GetOrgConfig(ctx, orgID)
	if err != nil {
		return fmt.Errorf("gitlab.validateInstallationOverride: %w", err)
	}
	if !cfg.AllowProjectOverride {
		return ErrOverrideNotAllowed
	}
	_, err = s.repo.GetInstallationByID(ctx, orgID, *installationID)
	return err
}

func (s *Service) SetAssignmentInstallation(ctx context.Context, orgID, id string, installationID *string) (*ProjectAssignment, error) {
	if err := s.validateInstallationOverride(ctx, orgID, installationID); err != nil {
		return nil, fmt.Errorf("gitlab.SetAssignmentInstallation: %w", err)
	}
	if err := s.repo.SetAssignmentInstallation(ctx, orgID, id, installationID); err != nil {
		return nil, fmt.Errorf("gitlab.SetAssignmentInstallation: %w", err)
	}
	return s.repo.GetAssignment(ctx, orgID, id)
}

func (s *Service) GetAssignment(ctx context.Context, orgID, id string) (*ProjectAssignment, error) {
	return s.repo.GetAssignment(ctx, orgID, id)
}

func (s *Service) ListAssignments(ctx context.Context, claims *auth.Claims, groupID *string) ([]ProjectAssignment, error) {
	if groupID != nil {
		level, err := s.groups.Access(ctx, claims, *groupID)
		if errors.Is(err, groups.ErrNotFound) {
			return nil, ErrGroupNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("gitlab.ListAssignments: %w", err)
		}
		if level < groups.LevelMentor {
			return nil, ErrForbidden
		}
	}
	ids, scoped, err := s.groups.MentoredIDs(ctx, claims)
	if err != nil {
		return nil, fmt.Errorf("gitlab.ListAssignments: %w", err)
	}
	return s.repo.ListAssignments(ctx, claims.OrgID, AssignmentScope{RootGroupID: groupID, Scoped: scoped, GroupIDs: ids})
}

func (s *Service) ListGroupAssignments(ctx context.Context, orgID, groupID string) ([]ProjectAssignment, error) {
	return s.repo.ListAssignments(ctx, orgID, AssignmentScope{RootGroupID: &groupID})
}

func (s *Service) UpdateAssignment(ctx context.Context, orgID, id string, p AssignmentPatch) (*ProjectAssignment, error) {
	return s.repo.UpdateAssignment(ctx, orgID, id, p)
}

func (s *Service) DeleteAssignment(ctx context.Context, orgID, id string) error {
	return s.repo.DeleteAssignment(ctx, orgID, id)
}

func (s *Service) PublishAssignment(ctx context.Context, orgID, assignmentID string) (*ProjectAssignment, error) {
	a, err := s.repo.SetAssignmentStatus(ctx, orgID, assignmentID, AssignmentStatusDraft, AssignmentStatusActive)
	if err != nil {
		return nil, fmt.Errorf("gitlab.PublishAssignment: %w", err)
	}
	teams, err := s.repo.ListTeams(ctx, orgID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: publish assignment: list teams: %w", err)
	}
	for _, t := range teams {
		if err := s.enqueueProvisionTeam(ctx, orgID, t.ID, true); err != nil {
			slog.ErrorContext(ctx, "gitlab: enqueue provision_team on publish failed", "team_id", t.ID, "error", err)
		}
	}
	return a, nil
}

func (s *Service) CreateTeamWithMembers(ctx context.Context, orgID, userID, assignmentID, name, slug string, memberUserIDs []string) (*ProjectTeam, error) {
	var team *ProjectTeam
	var active bool
	err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		var err error
		team, active, err = s.CreateTeamWithMembersTx(ctx, tx, orgID, userID, assignmentID, name, slug, memberUserIDs)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("gitlab.CreateTeam: %w", err)
	}
	if active {
		s.EnqueueNewTeamProvision(ctx, orgID, team.ID)
	}
	return team, nil
}

func (s *Service) CreateTeamWithMembersTx(ctx context.Context, tx pgx.Tx, orgID, userID, assignmentID, name, slug string, memberUserIDs []string) (*ProjectTeam, bool, error) {
	var status string
	var groupID *string
	err := tx.QueryRow(ctx,
		`SELECT status, group_id::text FROM project_assignments WHERE id = $1 AND org_id = $2 FOR SHARE`,
		assignmentID, orgID).Scan(&status, &groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, fmt.Errorf("gitlab: lock assignment: %w", err)
	}
	if status != AssignmentStatusDraft && status != AssignmentStatusActive {
		return nil, false, fmt.Errorf("%w: assignment is %s", ErrConflict, status)
	}
	if groupID != nil {
		if err := requireGroupStudents(ctx, tx, *groupID, memberUserIDs); err != nil {
			return nil, false, err
		}
	}
	createdBy := userID
	members := make([]ProjectTeamMember, 0, len(memberUserIDs))
	for _, uid := range memberUserIDs {
		members = append(members, ProjectTeamMember{
			UserID:            uid,
			Role:              MemberRoleMember,
			GitlabAccessLevel: AccessLevelDeveloper,
			AddedBy:           &createdBy,
		})
	}
	team, err := CreateTeamWithMembersTx(ctx, tx, ProjectTeam{
		OrgID:        orgID,
		AssignmentID: assignmentID,
		Name:         name,
		Slug:         slug,
		CreatedBy:    &createdBy,
	}, members)
	if err != nil {
		return nil, false, err
	}
	return team, status == AssignmentStatusActive, nil
}

func (s *Service) EnqueueNewTeamProvision(ctx context.Context, orgID, teamID string) {
	if err := s.enqueueProvisionTeam(ctx, orgID, teamID, true); err != nil {
		slog.ErrorContext(ctx, "gitlab: enqueue provision_team on team create failed", "team_id", teamID, "error", err)
	}
}

func (s *Service) ListTeams(ctx context.Context, orgID, assignmentID string) ([]ProjectTeam, error) {
	if _, err := s.repo.GetAssignment(ctx, orgID, assignmentID); err != nil {
		return nil, fmt.Errorf("gitlab.ListTeams: %w", err)
	}
	return s.repo.ListTeams(ctx, orgID, assignmentID)
}

func (s *Service) DeleteTeam(ctx context.Context, orgID, teamID string) error {
	return s.repo.DeleteTeam(ctx, orgID, teamID)
}

func (s *Service) ReprovisionTeam(ctx context.Context, orgID, teamID string) error {
	if _, err := s.repo.GetTeam(ctx, orgID, teamID); err != nil {
		return fmt.Errorf("gitlab.ReprovisionTeam: %w", err)
	}
	return s.enqueueProvisionTeam(ctx, orgID, teamID, false)
}

func (s *Service) enqueueProvisionTeam(ctx context.Context, orgID, teamID string, idempotent bool) error {
	timeout := provisionTeamTimeoutMS
	params := jobs.EnqueueParams{
		Handler:   jobProvisionTeam,
		Priority:  jobs.PriorityHigh,
		Payload:   map[string]string{"team_id": teamID},
		OrgID:     &orgID,
		TimeoutMS: &timeout,
	}
	if idempotent {
		key := "gl-prov-" + teamID
		params.IdempotencyKey = &key
	}
	_, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, params)
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return fmt.Errorf("gitlab: enqueue provision_team: %w", err)
	}
	return nil
}

func (s *Service) ProvisionTeam(ctx context.Context, teamID string) error {
	team, err := s.repo.GetTeamByID(ctx, teamID)
	if err != nil {
		return fmt.Errorf("gitlab: provision team: get team: %w", err)
	}
	assignment, err := s.repo.GetAssignmentByID(ctx, team.AssignmentID)
	if err != nil {
		return fmt.Errorf("gitlab: provision team: get assignment: %w", err)
	}
	if assignment.TemplateProjectID == nil && (assignment.TemplateProjectPath == nil || *assignment.TemplateProjectPath == "") {
		err := fmt.Errorf("assignment %s has no template project configured (neither template_project_id nor template_project_path)", assignment.ID)
		s.markTeamProvisionFailed(ctx, teamID, err)
		return err
	}

	if err := s.repo.SetTeamProvisionStatus(ctx, teamID, ProvisionProvisioning, nil); err != nil {
		return fmt.Errorf("gitlab.ProvisionTeam: %w", err)
	}

	if stepsErr := s.provisionTeamSteps(ctx, team, assignment); stepsErr != nil {
		msg := stepsErr.Error()
		if err := s.repo.SetTeamProvisionStatus(ctx, teamID, ProvisionFailed, &msg); err != nil {
			slog.ErrorContext(ctx, "gitlab: mark team provision failed", "team_id", teamID, "error", err)
		}
		return stepsErr
	}
	return s.repo.MarkTeamReady(ctx, teamID)
}

func (s *Service) provisionTeamSteps(ctx context.Context, team *ProjectTeam, assignment *ProjectAssignment) error {
	client, err := s.clientFor(ctx, assignment.OrgID, assignment.InstallationID)
	if err != nil {
		return fmt.Errorf("resolve installation client: %w", err)
	}
	inst, err := s.resolveInstallation(ctx, assignment.OrgID, assignment.InstallationID)
	if err != nil {
		return fmt.Errorf("get installation: %w", err)
	}
	if inst.RootGroupID == nil {
		return fmt.Errorf("installation has no root_group_id configured")
	}

	template, err := s.resolveTemplateProject(ctx, client, assignment)
	if err != nil {
		return fmt.Errorf("resolve template project: %w", err)
	}

	groupID := assignment.GitlabGroupID
	if groupID == nil {
		groupPath := "asg-" + assignment.ID
		group, err := client.CreateGroup(ctx, assignment.Title, groupPath, *inst.RootGroupID, assignment.Visibility)
		if err != nil {
			return fmt.Errorf("create assignment subgroup: %w", err)
		}
		if err := s.repo.SetAssignmentGroup(ctx, assignment.ID, group.ID, group.FullPath); err != nil {
			return fmt.Errorf("persist assignment subgroup: %w", err)
		}
		groupID = &group.ID
	}

	projectID := team.GitlabProjectID
	if projectID == nil {
		fork, err := client.ForkProject(ctx, template.ID, *groupID, team.Slug, team.Name)
		if err != nil {
			return fmt.Errorf("fork template project: %w", err)
		}
		if err := s.repo.SetTeamForkResult(ctx, team.ID, fork.ID, fork.PathWithNamespace, fork.WebURL); err != nil {
			return fmt.Errorf("persist forked project: %w", err)
		}
		projectID = &fork.ID

		if _, err := client.UpdateProject(ctx, *projectID, assignment.Visibility); err != nil {
			return fmt.Errorf("set fork visibility: %w", err)
		}
	}

	if err := s.pollImportFinished(ctx, client, *projectID); err != nil {
		return fmt.Errorf("wait for fork import: %w", err)
	}

	if assignment.ProtectDefaultBranch {
		if err := client.ProtectBranch(ctx, *projectID, assignment.DefaultBranch, AccessLevelDeveloper, AccessLevelMaintainer); err != nil {
			return fmt.Errorf("protect default branch: %w", err)
		}
	}

	if team.GitlabHookID == nil {
		if err := s.registerTeamWebhook(ctx, client, team, *projectID, assignment.InstallationID); err != nil {
			return fmt.Errorf("register webhook: %w", err)
		}
	}

	if err := s.SyncTeamMembers(ctx, team.ID); err != nil {
		return fmt.Errorf("sync members: %w", err)
	}
	return nil
}

func (s *Service) registerTeamWebhook(ctx context.Context, client *Client, team *ProjectTeam, projectID int64, installationID *string) error {
	secret, instID, err := s.ensureWebhookSecret(ctx, team.OrgID, installationID)
	if err != nil {
		return fmt.Errorf("ensure webhook secret: %w", err)
	}
	hook, err := client.AddProjectHook(ctx, projectID, s.webhookURL(), secret)
	if err != nil {
		return fmt.Errorf("add project hook: %w", err)
	}
	if err := s.repo.SetTeamHookID(ctx, team.ID, hook.ID); err != nil {
		return fmt.Errorf("persist hook id: %w", err)
	}

	if err := s.repo.SetInstallationWebhookMode(ctx, instID, "webhook"); err != nil {
		slog.ErrorContext(ctx, "gitlab: set installation webhook mode failed", "installation_id", instID, "error", err)
	}
	return nil
}

func (s *Service) ensureWebhookSecret(ctx context.Context, orgID string, installationID *string) (secret, resolvedInstallationID string, err error) {
	inst, err := s.resolveInstallation(ctx, orgID, installationID)
	if err != nil {
		return "", "", fmt.Errorf("get installation: %w", err)
	}
	if inst.WebhookSecretEnc != nil {
		dec, err := s.vault.Decrypt(inst.WebhookSecretEnc)
		if err != nil {
			return "", "", fmt.Errorf("decrypt webhook secret: %w", err)
		}
		return string(dec), inst.ID, nil
	}

	secret, err = randomState()
	if err != nil {
		return "", "", fmt.Errorf("generate webhook secret: %w", err)
	}
	enc, err := s.vault.Encrypt([]byte(secret))
	if err != nil {
		return "", "", fmt.Errorf("encrypt webhook secret: %w", err)
	}
	if err := s.repo.SetInstallationWebhookSecret(ctx, inst.ID, enc); err != nil {
		return "", "", fmt.Errorf("persist webhook secret: %w", err)
	}
	return secret, inst.ID, nil
}

func (s *Service) webhookURL() string {
	return s.cfg.BackendURL + "/api/gitlab/webhook"
}

func (s *Service) resolveTemplateProject(ctx context.Context, client *Client, assignment *ProjectAssignment) (*Project, error) {
	var project *Project
	var err error
	if assignment.TemplateProjectID != nil {
		project, err = client.GetProject(ctx, *assignment.TemplateProjectID)
	} else {
		project, err = client.GetProjectByPath(ctx, *assignment.TemplateProjectPath)
	}
	if err != nil {
		return nil, fmt.Errorf("look up template project: %w", err)
	}
	if project.Visibility == "public" {
		return nil, fmt.Errorf("template project %q is public — it must be private or internal before any team can fork it", project.PathWithNamespace)
	}
	if assignment.TemplateProjectID == nil {
		if err := s.repo.SetAssignmentTemplateID(ctx, assignment.ID, project.ID); err != nil {
			return nil, fmt.Errorf("persist resolved template project id: %w", err)
		}
	}
	return project, nil
}

const (
	importPollInterval = 3 * time.Second
	importPollAttempts = 30
)

func (s *Service) pollImportFinished(ctx context.Context, client *Client, projectID int64) error {
	for attempt := 0; attempt < importPollAttempts; attempt++ {
		project, err := client.GetProject(ctx, projectID)
		if err != nil {
			return fmt.Errorf("gitlab.pollImportFinished: %w", err)
		}
		switch project.ImportStatus {
		case "", "none", "finished":
			return nil
		case "failed":
			return fmt.Errorf("gitlab reported import failed for project %d", projectID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(importPollInterval):
		}
	}
	return fmt.Errorf("import for project %d did not finish within %d attempts", projectID, importPollAttempts)
}
