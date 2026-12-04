package gitlab

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/notifications"
)

func (s *Service) CreateCheckpoint(ctx context.Context, orgID, assignmentID string, cp ProjectCheckpoint) (*ProjectCheckpoint, error) {
	if cp.Position <= 0 {
		pos, err := s.repo.NextCheckpointPosition(ctx, assignmentID)
		if err != nil {
			return nil, fmt.Errorf("gitlab: create checkpoint: %w", err)
		}
		cp.Position = pos
	}

	if cp.Kind == "" {
		cp.Kind = CheckpointKindMilestone
	}
	cp.OrgID = orgID
	cp.AssignmentID = assignmentID
	created, err := s.repo.CreateCheckpoint(ctx, cp)
	if err != nil {
		return nil, fmt.Errorf("gitlab: create checkpoint: %w", err)
	}
	s.maybeCreateGitlabMilestone(ctx, orgID, created)
	return created, nil
}

func (s *Service) maybeCreateGitlabMilestone(ctx context.Context, orgID string, cp *ProjectCheckpoint) {
	assignment, err := s.repo.GetAssignment(ctx, orgID, cp.AssignmentID)
	if err != nil || assignment.GitlabGroupID == nil {
		return
	}
	client, err := s.clientFor(ctx, orgID, assignment.InstallationID)
	if err != nil {
		return
	}
	var dueDate *string
	if cp.DueAt != nil {
		d := cp.DueAt.Format("2006-01-02")
		dueDate = &d
	}
	milestone, err := client.CreateGroupMilestone(ctx, *assignment.GitlabGroupID, cp.Title, dueDate)
	if err != nil {
		slog.WarnContext(ctx, "gitlab: create group milestone failed (continuing without it — burndown/issue mapping stays unset for this checkpoint)",
			"checkpoint_id", cp.ID, "assignment_id", cp.AssignmentID, "error", err)
		return
	}
	if err := s.repo.SetCheckpointMilestoneID(ctx, cp.ID, milestone.ID); err != nil {
		slog.ErrorContext(ctx, "gitlab: set checkpoint milestone id failed", "checkpoint_id", cp.ID, "milestone_id", milestone.ID, "error", err)
		return
	}
	cp.GitlabMilestoneID = &milestone.ID
}

func (s *Service) ListCheckpoints(ctx context.Context, orgID, assignmentID string) ([]CheckpointWithSubmissions, error) {
	list, err := s.repo.ListCheckpoints(ctx, orgID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list checkpoints: %w", err)
	}
	return list, nil
}

func (s *Service) GetCheckpoint(ctx context.Context, orgID, id string) (*ProjectCheckpoint, error) {
	return s.repo.GetCheckpoint(ctx, orgID, id)
}

func (s *Service) UpdateCheckpoint(ctx context.Context, orgID, id string, patch CheckpointPatch) (*ProjectCheckpoint, error) {
	return s.repo.UpdateCheckpoint(ctx, orgID, id, patch)
}

func (s *Service) DeleteCheckpoint(ctx context.Context, orgID, id string) error {
	return s.repo.DeleteCheckpoint(ctx, orgID, id)
}

func (s *Service) ListSubmissions(ctx context.Context, orgID, checkpointID string) ([]ProjectTeamCheckpoint, error) {
	if _, err := s.repo.GetCheckpoint(ctx, orgID, checkpointID); err != nil {
		return nil, fmt.Errorf("gitlab.ListSubmissions: %w", err)
	}
	return s.repo.ListTeamCheckpointsByCheckpoint(ctx, checkpointID)
}

func (s *Service) GradeSubmission(ctx context.Context, orgID, teamID, checkpointID string, gradedBy string, patch GradePatch) (*ProjectTeamCheckpoint, error) {
	if patch.Score < 0 || patch.Score > MaxCheckpointScore {
		return nil, fmt.Errorf("gitlab.GradeSubmission: %w", ErrScoreOutOfRange)
	}
	if _, err := s.repo.GetTeam(ctx, orgID, teamID); err != nil {
		return nil, fmt.Errorf("gitlab.GradeSubmission: %w", err)
	}
	if _, err := s.repo.GetCheckpoint(ctx, orgID, checkpointID); err != nil {
		return nil, fmt.Errorf("gitlab.GradeSubmission: %w", err)
	}
	updated, err := s.repo.GradeTeamCheckpoint(ctx, teamID, checkpointID, patch.Score, patch.Feedback, gradedBy)
	if err != nil {
		return nil, fmt.Errorf("gitlab: grade submission: %w", err)
	}
	return updated, nil
}

func (s *Service) PostCheckpointComment(ctx context.Context, orgID, teamID, checkpointID, body string) error {
	team, err := s.repo.GetTeam(ctx, orgID, teamID)
	if err != nil {
		return fmt.Errorf("gitlab.PostCheckpointComment: %w", err)
	}
	if team.GitlabProjectID == nil {
		return fmt.Errorf("gitlab: post checkpoint comment: %w: team has no provisioned GitLab project", ErrConflict)
	}
	ptc, err := s.repo.GetTeamCheckpoint(ctx, teamID, checkpointID)
	if err != nil {
		return fmt.Errorf("gitlab.PostCheckpointComment: %w", err)
	}
	if ptc.MRIID == nil {
		return fmt.Errorf("gitlab: post checkpoint comment: %w: no merge request submitted for this checkpoint yet", ErrConflict)
	}
	assignment, err := s.repo.GetAssignmentByID(ctx, team.AssignmentID)
	if err != nil {
		return fmt.Errorf("gitlab: post checkpoint comment: get assignment: %w", err)
	}
	client, err := s.clientFor(ctx, orgID, assignment.InstallationID)
	if err != nil {
		return fmt.Errorf("gitlab: post checkpoint comment: %w", err)
	}
	if _, err := client.CreateMRNote(ctx, *team.GitlabProjectID, *ptc.MRIID, body); err != nil {
		return fmt.Errorf("gitlab: post checkpoint comment: %w", err)
	}
	return nil
}

func (s *Service) TryMergeCheckpoint(ctx context.Context, orgID, teamID, checkpointID string) (*ProjectTeamCheckpoint, error) {
	team, err := s.repo.GetTeam(ctx, orgID, teamID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: get team: %w", err)
	}
	if team.GitlabProjectID == nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: %w: team has no provisioned GitLab project", ErrConflict)
	}

	cp, err := s.repo.GetCheckpoint(ctx, orgID, checkpointID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: get checkpoint: %w", err)
	}
	assignment, err := s.repo.GetAssignment(ctx, orgID, cp.AssignmentID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: get assignment: %w", err)
	}

	ptc, err := s.repo.GetTeamCheckpoint(ctx, teamID, checkpointID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: get team checkpoint: %w", err)
	}
	if ptc.Status == CheckpointStatusMerged || ptc.Status == CheckpointStatusGraded {
		return ptc, nil
	}
	if ptc.MRIID == nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: %w: no merge request submitted for this checkpoint yet", ErrConflict)
	}

	late := ptc.IsLate || (cp.DueAt != nil && time.Now().After(*cp.DueAt))
	if late && !cp.AllowLate {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: %w", ErrLateNotAllowed)
	}
	if ptc.ApprovalsCount < assignment.RequiredApprovals {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: %w: %d of %d required approvals",
			ErrInsufficientApprovals, ptc.ApprovalsCount, assignment.RequiredApprovals)
	}
	if cp.RequiresCIPass && ptc.CIStatus != CIStatusSuccess {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: %w: CI status is %q, not %q", ErrConflict, ptc.CIStatus, CIStatusSuccess)
	}

	client, err := s.clientFor(ctx, orgID, assignment.InstallationID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: resolve client: %w", err)
	}
	if _, err := client.MergeMergeRequest(ctx, *team.GitlabProjectID, *ptc.MRIID); err != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: gitlab merge call: %w", err)
	}

	members, listErr := s.repo.ListTeamMembers(ctx, teamID)
	if listErr != nil {
		slog.ErrorContext(ctx, "gitlab: try merge checkpoint: list team members for notification failed", "team_id", teamID, "error", listErr)
	}
	var updated *ProjectTeamCheckpoint
	txErr := s.repo.tx(ctx, func(tx pgx.Tx) error {
		var setErr error
		updated, setErr = s.repo.SetTeamCheckpointStatus(ctx, tx, teamID, checkpointID, CheckpointStatusMerged)
		if setErr != nil {
			return setErr
		}
		if len(members) == 0 || s.notifications == nil {
			return nil
		}
		recipients := make([]string, 0, len(members))
		for _, m := range members {
			recipients = append(recipients, m.UserID)
		}
		return s.notifications.NotifyMany(ctx, tx, notifications.New{
			OrgID:      orgID,
			Type:       "gitlab.mr_merged",
			Title:      fmt.Sprintf("Checkpoint %q was merged", cp.Title),
			LinkURL:    updated.MRWebURL,
			EntityType: strPtr("project_team_checkpoint"),
			EntityID:   &updated.ID,
			Priority:   notifications.PriorityNormal,
			DedupeKey:  fmt.Sprintf("gitlab.checkpoint_merged:%s", updated.ID),
		}, recipients)
	})
	if txErr != nil {
		return nil, fmt.Errorf("gitlab: try merge checkpoint: record merged status: %w", txErr)
	}
	return updated, nil
}

func mrStateToCheckpointStatus(state string) *string {
	var status string
	switch state {
	case MRStateOpened:
		status = CheckpointStatusSubmitted
	case MRStateMerged:
		status = CheckpointStatusMerged
	default:
		return nil
	}
	return &status
}

func (s *Service) bindMRToCheckpoint(ctx context.Context, team *ProjectTeam, mr *GitlabMergeRequest, state string) error {
	cp, err := s.repo.FindOpenCheckpointForTeam(ctx, team.AssignmentID, team.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return fmt.Errorf("find open checkpoint for mr bind: %w", err)
	}

	_, getErr := s.repo.GetTeamCheckpoint(ctx, team.ID, cp.ID)
	firstActivation := errors.Is(getErr, ErrNotFound)
	if getErr != nil && !firstActivation {
		return fmt.Errorf("get team checkpoint before bind: %w", getErr)
	}

	var mrID int64
	if mr.MRID != nil {
		mrID = *mr.MRID
	}
	var webURL string
	if mr.WebURL != nil {
		webURL = *mr.WebURL
	}
	newStatus := mrStateToCheckpointStatus(state)

	updated, err := s.repo.UpsertTeamCheckpointMR(ctx, team.OrgID, team.ID, cp.ID, mr.MRIID, mrID, webURL, state, newStatus)
	if err != nil {
		return fmt.Errorf("upsert team checkpoint mr: %w", err)
	}

	if firstActivation {
		s.maybeCreateEEApprovalRule(ctx, team, cp)
	}

	if err := s.repo.RecomputeCheckpointApprovals(ctx, mr.ID); err != nil {
		slog.ErrorContext(ctx, "gitlab: recompute checkpoint approvals after mr bind failed", "mr_id", mr.ID, "error", err)
	}

	switch state {
	case MRStateOpened:
		s.notifyTeam(ctx, team, notifications.New{
			Type:       "gitlab.review_requested",
			Title:      fmt.Sprintf("Merge request opened for %q — review requested", cp.Title),
			LinkURL:    mr.WebURL,
			EntityType: strPtr("project_team_checkpoint"),
			EntityID:   &updated.ID,
			Priority:   notifications.PriorityNormal,
			DedupeKey:  fmt.Sprintf("gitlab.review_requested:%s:%d", team.ID, mr.MRIID),
		})
	case MRStateMerged:
		s.notifyTeam(ctx, team, notifications.New{
			Type:       "gitlab.mr_merged",
			Title:      fmt.Sprintf("Merge request for %q was merged", cp.Title),
			LinkURL:    mr.WebURL,
			EntityType: strPtr("project_team_checkpoint"),
			EntityID:   &updated.ID,
			Priority:   notifications.PriorityNormal,
			DedupeKey:  fmt.Sprintf("gitlab.mr_merged:%s:%d", team.ID, mr.MRIID),
		})
	}
	return nil
}

func (s *Service) maybeCreateEEApprovalRule(ctx context.Context, team *ProjectTeam, cp *ProjectCheckpoint) {
	if team.GitlabProjectID == nil {
		return
	}
	assignment, err := s.repo.GetAssignmentByID(ctx, cp.AssignmentID)
	if err != nil {
		slog.WarnContext(ctx, "gitlab: ee approval rule: resolve assignment failed", "checkpoint_id", cp.ID, "error", err)
		return
	}
	inst, err := s.resolveInstallation(ctx, team.OrgID, assignment.InstallationID)
	if err != nil {
		return
	}
	if inst.Tier != TierPremium && inst.Tier != TierUltimate {
		return
	}
	client, err := s.clientFor(ctx, team.OrgID, assignment.InstallationID)
	if err != nil {
		slog.WarnContext(ctx, "gitlab: ee approval rule: resolve client failed", "team_id", team.ID, "error", err)
		return
	}
	name := fmt.Sprintf("MindForge: %s", cp.Title)
	if _, err := client.CreateApprovalRule(ctx, *team.GitlabProjectID, name, assignment.RequiredApprovals); err != nil {
		slog.WarnContext(ctx, "gitlab: ee approval rule creation failed (continuing without it — MindForge's own gate still enforces the requirement)",
			"team_id", team.ID, "checkpoint_id", cp.ID, "error", err)
	}
}

func (s *Service) mirrorPipelineToCheckpoint(ctx context.Context, team *ProjectTeam, pipelineID int64, status string, webURL *string) error {
	cp, err := s.repo.FindOpenCheckpointForTeam(ctx, team.AssignmentID, team.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return fmt.Errorf("find open checkpoint for pipeline mirror: %w", err)
	}

	updated, err := s.repo.UpdateTeamCheckpointCIStatus(ctx, team.ID, cp.ID, status, pipelineID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return fmt.Errorf("update checkpoint ci status: %w", err)
	}

	if status == CIStatusFailed {
		s.notifyTeam(ctx, team, notifications.New{
			Type:       "gitlab.ci_failed",
			Title:      fmt.Sprintf("CI failed on %s", team.Name),
			Body:       strPtr(fmt.Sprintf("The pipeline for checkpoint %q failed.", cp.Title)),
			LinkURL:    webURL,
			EntityType: strPtr("project_team_checkpoint"),
			EntityID:   &updated.ID,
			Priority:   notifications.PriorityHigh,
			DedupeKey:  fmt.Sprintf("gitlab.ci_failed:%s:%d", team.ID, pipelineID),
			AlsoEmail:  true,
		})
	}
	return nil
}

func (s *Service) notifyTeam(ctx context.Context, team *ProjectTeam, n notifications.New) {
	if s.notifications == nil {
		return
	}
	members, err := s.repo.ListTeamMembers(ctx, team.ID)
	if err != nil {
		slog.ErrorContext(ctx, "gitlab: notify team: list members failed", "team_id", team.ID, "type", n.Type, "error", err)
		return
	}
	recipients := make([]string, 0, len(members))
	for _, m := range members {
		recipients = append(recipients, m.UserID)
	}
	if len(recipients) == 0 {
		return
	}
	n.OrgID = team.OrgID
	if err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		return s.notifications.NotifyMany(ctx, tx, n, recipients)
	}); err != nil {
		slog.ErrorContext(ctx, "gitlab: notify team failed", "team_id", team.ID, "type", n.Type, "error", err)
	}
}

func (s *Service) notifyUser(ctx context.Context, orgID, userID string, n notifications.New) {
	if s.notifications == nil {
		return
	}
	n.OrgID = orgID
	n.UserID = userID
	if err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		return s.notifications.Notify(ctx, tx, n)
	}); err != nil {
		slog.ErrorContext(ctx, "gitlab: notify user failed", "user_id", userID, "type", n.Type, "error", err)
	}
}

func strPtr(s string) *string { return &s }
