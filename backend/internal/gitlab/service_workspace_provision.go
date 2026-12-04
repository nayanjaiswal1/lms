package gitlab

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

const workspaceGitlabGroupName = "Project Workspaces"

type WorkspaceTeamMember struct {
	UserID string

	Lead bool
}

func (s *Service) ProvisionWorkspaceProject(ctx context.Context, orgID, userID, title, slug string, installationID *string, members []WorkspaceTeamMember) (*ProjectTeam, error) {
	assignment, err := s.repo.CreateAssignment(ctx, ProjectAssignment{
		OrgID: orgID, Title: title, Slug: slug,
		Visibility: VisibilityPrivate, RequiredApprovals: 1, DefaultBranch: "main",
		CreatedBy: userID, InstallationID: installationID,
	})
	if err != nil {
		return nil, fmt.Errorf("gitlab: provision workspace project: create assignment: %w", err)
	}

	team, err := s.repo.CreateTeam(ctx, ProjectTeam{OrgID: orgID, AssignmentID: assignment.ID, Name: title, Slug: slug, CreatedBy: &userID})
	if err != nil {
		return nil, fmt.Errorf("gitlab: provision workspace project: create team: %w", err)
	}

	if err := s.provisionWorkspaceTeamSteps(ctx, team, assignment); err != nil {
		s.markTeamProvisionFailed(ctx, team.ID, err)
		return nil, fmt.Errorf("gitlab: provision workspace project: %w", err)
	}
	if err := s.repo.MarkTeamReady(ctx, team.ID); err != nil {
		return nil, fmt.Errorf("gitlab: provision workspace project: mark ready: %w", err)
	}

	for _, m := range members {
		role, accessLevel := MemberRoleMember, AccessLevelDeveloper
		if m.Lead {
			role, accessLevel = MemberRoleLead, AccessLevelMaintainer
		}
		if _, err := s.AddTeamMember(ctx, orgID, team.ID, m.UserID, role, accessLevel, userID); err != nil {
			slog.ErrorContext(ctx, "gitlab: provision workspace project: add member failed", "team_id", team.ID, "user_id", m.UserID, "error", err)
		}
	}

	return s.repo.GetTeamByID(ctx, team.ID)
}

func (s *Service) provisionWorkspaceTeamSteps(ctx context.Context, team *ProjectTeam, assignment *ProjectAssignment) error {
	client, err := s.clientFor(ctx, assignment.OrgID, assignment.InstallationID)
	if err != nil {
		return fmt.Errorf("resolve installation client: %w", err)
	}
	inst, err := s.resolveInstallation(ctx, assignment.OrgID, assignment.InstallationID)
	if err != nil {
		return fmt.Errorf("get installation: %w", err)
	}
	if inst.RootGroupID == nil {
		return errors.New("installation has no root_group_id configured")
	}

	groupPath := "ws-" + assignment.ID
	group, err := client.CreateGroup(ctx, workspaceGitlabGroupName, groupPath, *inst.RootGroupID, assignment.Visibility)
	if err != nil {
		return fmt.Errorf("create workspace subgroup: %w", err)
	}
	if err := s.repo.SetAssignmentGroup(ctx, assignment.ID, group.ID, group.FullPath); err != nil {
		return fmt.Errorf("persist workspace subgroup: %w", err)
	}

	project, err := client.CreateProject(ctx, group.ID, team.Name, team.Slug, assignment.Visibility)
	if err != nil {
		return fmt.Errorf("create workspace project: %w", err)
	}
	if err := s.repo.SetTeamForkResult(ctx, team.ID, project.ID, project.PathWithNamespace, project.WebURL); err != nil {
		return fmt.Errorf("persist workspace project: %w", err)
	}

	if err := s.registerTeamWebhook(ctx, client, team, project.ID, assignment.InstallationID); err != nil {
		return fmt.Errorf("register webhook: %w", err)
	}
	return nil
}

func (s *Service) GetTeam(ctx context.Context, orgID, teamID string) (*ProjectTeam, error) {
	return s.repo.GetTeam(ctx, orgID, teamID)
}

func (s *Service) ResolveGitlabUserID(ctx context.Context, orgID, userID string) (int64, bool, error) {
	conn, err := s.repo.GetConnection(ctx, orgID, userID)
	if errors.Is(err, ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("gitlab: resolve gitlab user id: %w", err)
	}
	return conn.GitlabUserID, true, nil
}

func (s *Service) GrantWorkspaceAccess(ctx context.Context, orgID, teamID, userID string, lead bool) error {
	role, accessLevel := MemberRoleMember, AccessLevelDeveloper
	if lead {
		role, accessLevel = MemberRoleLead, AccessLevelMaintainer
	}
	if _, err := s.AddTeamMember(ctx, orgID, teamID, userID, role, accessLevel, userID); err != nil {
		return fmt.Errorf("gitlab: grant workspace access: %w", err)
	}
	return nil
}

func (s *Service) RevokeWorkspaceAccess(ctx context.Context, orgID, teamID, userID string) error {
	if err := s.RemoveTeamMember(ctx, orgID, teamID, userID); err != nil {
		return fmt.Errorf("gitlab: revoke workspace access: %w", err)
	}
	return nil
}
