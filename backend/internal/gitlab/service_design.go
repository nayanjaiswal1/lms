package gitlab

import (
	"context"
	"fmt"

	"github.com/mindforge/backend/internal/notifications"
)

func (s *Service) SubmitDesignProposal(ctx context.Context, orgID, userID, checkpointID, teamID, title string, description, link *string) (*ProjectDesignProposal, error) {
	team, err := s.repo.GetMyProject(ctx, orgID, userID, teamID)
	if err != nil {
		return nil, fmt.Errorf("gitlab.SubmitDesignProposal: %w", err)
	}
	checkpoint, err := s.repo.GetCheckpoint(ctx, orgID, checkpointID)
	if err != nil {
		return nil, fmt.Errorf("gitlab.SubmitDesignProposal: %w", err)
	}
	if checkpoint.AssignmentID != team.AssignmentID {
		return nil, ErrNotFound
	}
	return s.repo.CreateDesignProposal(ctx, ProjectDesignProposal{
		OrgID: orgID, CheckpointID: checkpointID, TeamID: teamID, SubmittedBy: userID,
		Title: title, Description: description, Link: link,
	})
}

func (s *Service) ListDesignProposals(ctx context.Context, orgID, userID, checkpointID, teamID string) ([]DesignProposalView, error) {
	if _, err := s.repo.GetMyProject(ctx, orgID, userID, teamID); err != nil {
		return nil, fmt.Errorf("gitlab.ListDesignProposals: %w", err)
	}
	return s.repo.ListDesignProposals(ctx, checkpointID, teamID, userID)
}

func (s *Service) ListDesignProposalsForCheckpoint(ctx context.Context, orgID, checkpointID, callerUserID string) ([]DesignProposalView, error) {
	if _, err := s.repo.GetCheckpoint(ctx, orgID, checkpointID); err != nil {
		return nil, fmt.Errorf("gitlab.ListDesignProposalsForCheckpoint: %w", err)
	}
	return s.repo.ListAllDesignProposalsForCheckpoint(ctx, checkpointID, callerUserID)
}

func (s *Service) VoteForProposal(ctx context.Context, orgID, userID, proposalID string) error {
	proposal, err := s.repo.GetDesignProposal(ctx, orgID, proposalID)
	if err != nil {
		return fmt.Errorf("gitlab.VoteForProposal: %w", err)
	}
	if _, err := s.repo.GetMyProject(ctx, orgID, userID, proposal.TeamID); err != nil {
		return fmt.Errorf("gitlab.VoteForProposal: %w", err)
	}
	return s.repo.VoteForProposal(ctx, proposalID, userID)
}

func (s *Service) RemoveVote(ctx context.Context, orgID, userID, proposalID string) error {
	proposal, err := s.repo.GetDesignProposal(ctx, orgID, proposalID)
	if err != nil {
		return fmt.Errorf("gitlab.RemoveVote: %w", err)
	}
	if _, err := s.repo.GetMyProject(ctx, orgID, userID, proposal.TeamID); err != nil {
		return fmt.Errorf("gitlab.RemoveVote: %w", err)
	}
	return s.repo.RemoveVote(ctx, proposalID, userID)
}

func (s *Service) AcceptDesignProposal(ctx context.Context, orgID, proposalID string) (*ProjectDesignProposal, error) {
	accepted, err := s.repo.AcceptDesignProposal(ctx, orgID, proposalID)
	if err != nil {
		return nil, fmt.Errorf("gitlab.AcceptDesignProposal: %w", err)
	}
	if team, err := s.repo.GetTeamByID(ctx, accepted.TeamID); err == nil {
		s.notifyTeam(ctx, team, notifications.New{
			Type:       "gitlab.design_proposal_accepted",
			Title:      fmt.Sprintf("%q was accepted", accepted.Title),
			EntityType: strPtr("project_design_proposal"),
			EntityID:   &accepted.ID,
			Priority:   notifications.PriorityNormal,
			DedupeKey:  fmt.Sprintf("gitlab.design_proposal_accepted:%s", accepted.ID),
		})
	}
	return accepted, nil
}

func (s *Service) DeleteDesignProposal(ctx context.Context, orgID, userID, id string) error {
	return s.repo.DeleteDesignProposal(ctx, orgID, id, userID)
}

func (s *Service) ProposalTeamID(ctx context.Context, orgID, proposalID string) (string, error) {
	p, err := s.repo.GetDesignProposal(ctx, orgID, proposalID)
	if err != nil {
		return "", fmt.Errorf("gitlab.ProposalTeamID: %w", err)
	}
	return p.TeamID, nil
}
