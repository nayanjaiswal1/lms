package gitlab

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
)

const jobTemplateSync = "gitlab.template_sync"

const templateSyncTimeoutMS = 180000

func (s *Service) RequestTemplateSync(ctx context.Context, orgID, assignmentID string) error {
	assignment, err := s.repo.GetAssignment(ctx, orgID, assignmentID)
	if err != nil {
		return fmt.Errorf("gitlab: request template sync: %w", err)
	}
	if assignment.TemplateProjectID == nil {
		return fmt.Errorf("gitlab: request template sync: %w: assignment has no resolved template project yet", ErrConflict)
	}
	timeout := templateSyncTimeoutMS
	if _, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler: jobTemplateSync, Priority: jobs.PriorityNormal,
		Payload: map[string]string{"assignment_id": assignmentID}, OrgID: &orgID, TimeoutMS: &timeout,
	}); err != nil {
		return fmt.Errorf("gitlab: enqueue template sync: %w", err)
	}
	return nil
}

func (s *Service) RunTemplateSync(ctx context.Context, assignmentID string) error {
	assignment, err := s.repo.GetAssignmentByID(ctx, assignmentID)
	if err != nil {
		return fmt.Errorf("gitlab: run template sync: get assignment: %w", err)
	}
	if assignment.TemplateProjectID == nil {
		return fmt.Errorf("gitlab: run template sync: assignment has no resolved template project")
	}
	client, err := s.clientFor(ctx, assignment.OrgID, assignment.InstallationID)
	if err != nil {
		return fmt.Errorf("gitlab: run template sync: resolve client: %w", err)
	}
	teams, err := s.repo.ListTeams(ctx, assignment.OrgID, assignmentID)
	if err != nil {
		return fmt.Errorf("gitlab: run template sync: list teams: %w", err)
	}

	title := fmt.Sprintf("Template sync: %s", assignment.Title)
	for _, team := range teams {
		if team.GitlabProjectID == nil {
			continue
		}
		_, err := client.CreateCrossForkMergeRequest(ctx, *assignment.TemplateProjectID, assignment.DefaultBranch,
			*team.GitlabProjectID, assignment.DefaultBranch, title)
		if err != nil {
			var apiErr *APIError
			if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
				continue
			}
			slog.ErrorContext(ctx, "gitlab: template sync: create cross-fork mr failed (continuing with remaining teams)",
				"assignment_id", assignmentID, "team_id", team.ID, "error", err)
			continue
		}
		s.notifyTeam(ctx, &team, notifications.New{
			Type:      "gitlab.template_synced",
			Title:     fmt.Sprintf("Template update available for %q", assignment.Title),
			Body:      strPtr("A merge request with the latest template changes has been opened on your team's project."),
			Priority:  notifications.PriorityNormal,
			DedupeKey: fmt.Sprintf("gitlab.template_synced:%s:%s", team.ID, title),
		})
	}
	return nil
}
