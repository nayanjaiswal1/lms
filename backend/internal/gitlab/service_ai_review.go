package gitlab

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/nayanjaiswal1/kit/llm"
)

const jobAIReviewMR = "gitlab.ai_review_mr"

const aiReviewMRTimeoutMS = 60000

const aiReviewMaxPromptTokens = 8000

const (
	aiReviewCharsPerToken = 4

	aiReviewMinCharsPerToken = 2

	aiReviewFitAttempts = 3
)

const aiReviewMaxFiles = 20

func (s *Service) enqueueAIReview(ctx context.Context, orgID, mrRowID string) error {
	timeout := aiReviewMRTimeoutMS
	if _, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler: jobAIReviewMR, Priority: jobs.PriorityBackground,
		Payload: map[string]string{"mr_id": mrRowID}, OrgID: &orgID, TimeoutMS: &timeout,
	}); err != nil {
		return fmt.Errorf("gitlab: enqueue ai_review_mr: %w", err)
	}
	return nil
}

func (s *Service) ReviewMergeRequest(ctx context.Context, mrRowID string) error {
	if s.aiProvider == nil || !s.aiProvider.Available() {
		return nil
	}

	mr, err := s.repo.GetMergeRequestByID(ctx, mrRowID)
	if err != nil {
		return fmt.Errorf("gitlab.ReviewMergeRequest: %w", err)
	}
	if mr.AIReviewedAt != nil {
		return nil
	}

	team, err := s.repo.GetTeamByID(ctx, mr.TeamID)
	if err != nil {
		return fmt.Errorf("gitlab: ai review: get team: %w", err)
	}
	if team.GitlabProjectID == nil {
		return nil
	}

	client, err := s.clientForTeam(ctx, mr.OrgID, team.AssignmentID)
	if err != nil {
		return fmt.Errorf("gitlab: ai review: resolve client: %w", err)
	}

	changes, err := client.GetMergeRequestChanges(ctx, *team.GitlabProjectID, mr.MRIID)
	if err != nil {
		return fmt.Errorf("gitlab: ai review: fetch changes: %w", err)
	}

	diffText, err := fitReviewPrompt(ctx, s.aiProvider, mr, changes.Changes)
	if err != nil {
		return fmt.Errorf("gitlab: ai review: %w", err)
	}
	if diffText == "" {
		return s.repo.MarkMergeRequestAIReviewed(ctx, mr.ID)
	}

	resp, err := s.aiProvider.Complete(ctx, llm.CompletionRequest{
		Feature:      "gitlab.ReviewMergeRequest",
		SystemPrompt: ai.MRCodeReviewSystemPrompt,
		UserPrompt:   diffText,
		MaxTokens:    600,
		Temperature:  0.3,
	})
	if err != nil {
		return fmt.Errorf("gitlab: ai review: call AI: %w", err)
	}

	if _, err := client.CreateMRNote(ctx, *team.GitlabProjectID, mr.MRIID, resp.Content); err != nil {
		return fmt.Errorf("gitlab: ai review: post note: %w", err)
	}
	return s.repo.MarkMergeRequestAIReviewed(ctx, mr.ID)
}

func fitReviewPrompt(ctx context.Context, provider llm.LLMProvider, mr *GitlabMergeRequest, changes []MRChange) (string, error) {
	maxDiffChars := aiReviewMaxPromptTokens * aiReviewCharsPerToken
	for range aiReviewFitAttempts {
		prompt := buildReviewPrompt(mr, changes, maxDiffChars)
		if prompt == "" {
			return "", nil
		}
		tokens, err := provider.CountTokens(ctx, llm.CompletionRequest{SystemPrompt: ai.MRCodeReviewSystemPrompt, UserPrompt: prompt})
		if errors.Is(err, llm.ErrTokenCountUnsupported) {
			return buildReviewPrompt(mr, changes, aiReviewMaxPromptTokens*aiReviewMinCharsPerToken), nil
		}
		if err != nil {
			return "", fmt.Errorf("count prompt tokens: %w", err)
		}
		if tokens <= aiReviewMaxPromptTokens {
			return prompt, nil
		}

		maxDiffChars = maxDiffChars * aiReviewMaxPromptTokens * 95 / (tokens * 100)
	}
	return buildReviewPrompt(mr, changes, maxDiffChars), nil
}

func buildReviewPrompt(mr *GitlabMergeRequest, changes []MRChange, maxDiffChars int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "MR title: %s\n", mr.Title)
	if mr.Description != nil && *mr.Description != "" {
		fmt.Fprintf(&b, "MR description: %s\n", *mr.Description)
	}
	b.WriteString("\nChanged files:\n")

	remaining := maxDiffChars
	shown := 0
	for _, c := range changes {
		if c.DeletedFile || shown >= aiReviewMaxFiles || remaining <= 0 {
			continue
		}
		path := c.NewPath
		if path == "" {
			path = c.OldPath
		}
		diff := c.Diff
		if len(diff) > remaining {
			cut := remaining
			for cut > 0 && !utf8.RuneStart(diff[cut]) {
				cut--
			}
			diff = diff[:cut] + "\n… (truncated)"
		}
		fmt.Fprintf(&b, "\n--- %s ---\n%s\n", path, diff)
		remaining -= len(diff)
		shown++
	}
	if shown == 0 {
		return ""
	}
	return b.String()
}
