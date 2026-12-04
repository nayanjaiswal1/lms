package gitlab

import (
	"context"
	"fmt"
	"log/slog"
)

const jobDeadlineSnapshot = "gitlab.deadline_snapshot"

const deadlineSnapshotTimeoutMS = 120000

func (s *Service) SnapshotDueCheckpoints(ctx context.Context) error {
	due, err := s.repo.ListDueCheckpointsNeedingSnapshot(ctx)
	if err != nil {
		return fmt.Errorf("gitlab: snapshot due checkpoints: list due: %w", err)
	}
	if len(due) == 0 {
		return nil
	}

	clientCache := map[string]*Client{}
	for _, d := range due {
		cacheKey := d.OrgID
		if d.InstallationID != nil {
			cacheKey += "|" + *d.InstallationID
		}
		client, ok := clientCache[cacheKey]
		if !ok {
			cl, err := s.clientFor(ctx, d.OrgID, d.InstallationID)
			if err != nil {
				slog.ErrorContext(ctx, "gitlab: snapshot due checkpoints: resolve client failed", "org_id", d.OrgID, "error", err)
				continue
			}
			clientCache[cacheKey] = cl
			client = cl
		}

		branch, err := client.GetBranch(ctx, d.GitlabProjectID, d.DefaultBranch)
		if err != nil {
			slog.ErrorContext(ctx, "gitlab: snapshot due checkpoints: get branch failed",
				"team_id", d.TeamID, "checkpoint_id", d.CheckpointID, "error", err)
			continue
		}
		if err := s.repo.SnapshotTeamCheckpoint(ctx, d.OrgID, d.TeamID, d.CheckpointID, branch.Commit.ID); err != nil {
			slog.ErrorContext(ctx, "gitlab: snapshot due checkpoints: persist snapshot failed",
				"team_id", d.TeamID, "checkpoint_id", d.CheckpointID, "error", err)
		}
	}
	return nil
}
