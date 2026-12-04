package gitlab

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
)

const (
	jobIngestEvent = "gitlab.ingest_event"
	jobCommitStats = "gitlab.commit_stats"
)

const (
	ingestEventTimeoutMS = 30000
	commitStatsTimeoutMS = 60000
)

const (
	glEventPush         = "Push Hook"
	glEventMergeRequest = "Merge Request Hook"
	glEventNote         = "Note Hook"
	glEventPipeline     = "Pipeline Hook"
	glEventIssue        = "Issue Hook"
)

func (s *Service) HandleWebhook(ctx context.Context, gitlabProjectID int64, eventType, eventUUID, token string, payload []byte) error {
	candidates, err := s.repo.ListTeamsByGitlabProjectID(ctx, gitlabProjectID)
	if err != nil {
		return fmt.Errorf("gitlab: handle webhook: resolve team: %w", err)
	}
	if len(candidates) == 0 {
		return nil
	}

	var team *ProjectTeam
	for i := range candidates {
		ok, err := s.webhookTokenMatches(ctx, &candidates[i], token)
		if err != nil {
			return fmt.Errorf("gitlab.HandleWebhook: %w", err)
		}
		if ok {
			team = &candidates[i]
			break
		}
	}
	if team == nil {
		return ErrInvalidWebhookToken
	}

	eventID := uuid.NewString()
	inserted, err := s.repo.InsertWebhookEvent(ctx, eventID, team.OrgID, gitlabProjectID, eventType, eventUUID, payload)
	if err != nil {
		return fmt.Errorf("gitlab: handle webhook: insert event: %w", err)
	}
	if !inserted {
		return nil
	}

	timeout := ingestEventTimeoutMS
	if _, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler:   jobIngestEvent,
		Priority:  jobs.PriorityHigh,
		Payload:   map[string]string{"event_id": eventID},
		OrgID:     &team.OrgID,
		TimeoutMS: &timeout,
	}); err != nil {
		return fmt.Errorf("gitlab: handle webhook: enqueue ingest_event: %w", err)
	}
	return nil
}

func (s *Service) webhookTokenMatches(ctx context.Context, team *ProjectTeam, token string) (bool, error) {
	assignment, err := s.repo.GetAssignmentByID(ctx, team.AssignmentID)
	if err != nil {
		return false, fmt.Errorf("gitlab: handle webhook: get assignment: %w", err)
	}
	inst, err := s.resolveInstallation(ctx, team.OrgID, assignment.InstallationID)
	if err != nil {
		return false, fmt.Errorf("gitlab: handle webhook: get installation: %w", err)
	}
	if inst.WebhookSecretEnc == nil {
		return false, nil
	}
	secret, err := s.vault.Decrypt(inst.WebhookSecretEnc)
	if err != nil {
		return false, fmt.Errorf("gitlab: handle webhook: decrypt webhook secret: %w", err)
	}
	return subtle.ConstantTimeCompare([]byte(token), secret) == 1, nil
}

func (s *Service) IngestEvent(ctx context.Context, eventID string) error {
	event, err := s.repo.GetWebhookEvent(ctx, eventID)
	if err != nil {
		return fmt.Errorf("gitlab: ingest event: get event: %w", err)
	}
	if event.ProjectID == nil {
		return s.repo.MarkWebhookEventStatus(ctx, eventID, WebhookEventIgnored, nil)
	}

	team, err := s.repo.GetTeamByOrgGitlabProjectID(ctx, event.OrgID, *event.ProjectID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			msg := "no project_teams row for this project_id"
			return s.repo.MarkWebhookEventStatus(ctx, eventID, WebhookEventIgnored, &msg)
		}
		return fmt.Errorf("gitlab: ingest event: resolve team: %w", err)
	}

	var dispatchErr error
	switch event.EventType {
	case glEventPush:
		dispatchErr = s.ingestPushEvent(ctx, team, event.Payload)
	case glEventMergeRequest:
		dispatchErr = s.ingestMergeRequestEvent(ctx, team, event.Payload)
	case glEventNote:
		dispatchErr = s.ingestNoteEvent(ctx, team, event.Payload)
	case glEventPipeline:
		dispatchErr = s.ingestPipelineEvent(ctx, team, event.Payload)
	case glEventIssue:
		dispatchErr = s.ingestIssueEvent(ctx, team, event.Payload)
	default:
		return s.repo.MarkWebhookEventStatus(ctx, eventID, WebhookEventIgnored, nil)
	}

	if dispatchErr != nil {
		msg := dispatchErr.Error()
		if markErr := s.repo.MarkWebhookEventStatus(ctx, eventID, WebhookEventFailed, &msg); markErr != nil {
			slog.ErrorContext(ctx, "gitlab: mark webhook event failed", "event_id", eventID, "error", markErr)
		}
		return fmt.Errorf("gitlab: ingest event %s (%s): %w", eventID, event.EventType, dispatchErr)
	}
	return s.repo.MarkWebhookEventStatus(ctx, eventID, WebhookEventDispatched, nil)
}

type pushEventPayload struct {
	Ref     string `json:"ref"`
	UserID  *int64 `json:"user_id"`
	Commits []struct {
		ID        string `json:"id"`
		Message   string `json:"message"`
		Timestamp string `json:"timestamp"`
		Author    struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`

		Added    []string `json:"added"`
		Modified []string `json:"modified"`
		Removed  []string `json:"removed"`
	} `json:"commits"`
}

func (s *Service) ingestPushEvent(ctx context.Context, team *ProjectTeam, raw []byte) error {
	var p pushEventPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("decode push event: %w", err)
	}
	branch := strings.TrimPrefix(p.Ref, "refs/heads/")

	var userID *string
	if p.UserID != nil {
		if id, err := s.repo.FindUserIDByGitlabUserID(ctx, team.OrgID, *p.UserID); err == nil {
			userID = id
		}
	}

	for _, c := range p.Commits {
		committedAt := parseGitlabTime(c.Timestamp)
		name, email, msg := c.Author.Name, c.Author.Email, c.Message
		if err := s.repo.UpsertCommit(ctx, GitlabCommit{
			OrgID: team.OrgID, TeamID: team.ID, SHA: c.ID, Branch: &branch,
			AuthorGitlabUserID: p.UserID, UserID: userID,
			AuthorEmail: &email, AuthorName: &name, Message: &msg,
			CommittedAt: committedAt,
		}); err != nil {
			return fmt.Errorf("upsert commit %s: %w", c.ID, err)
		}
		if len(c.Added) > 0 || len(c.Modified) > 0 || len(c.Removed) > 0 {
			if err := s.repo.UpsertCommitFiles(ctx, team.OrgID, team.ID, c.ID, p.UserID, userID, committedAt, c.Added, c.Modified, c.Removed); err != nil {
				slog.ErrorContext(ctx, "gitlab: upsert commit files failed", "team_id", team.ID, "sha", c.ID, "error", err)
			}
		}
		if committedAt != nil {
			if err := s.repo.FlagLateCommits(ctx, team.ID, *committedAt); err != nil {
				slog.ErrorContext(ctx, "gitlab: flag late commits failed", "team_id", team.ID, "sha", c.ID, "error", err)
			}
		}

		keys := extractTicketKeys(msg, branch)
		s.linkTicketKeys(ctx, team, keys, GitlabRefInfo{Kind: GitlabRefKindCommit, Ref: c.ID, AuthorUserID: userID, SourceBranch: branch})
		s.linkTicketKeys(ctx, team, keys, GitlabRefInfo{Kind: GitlabRefKindBranch, Ref: branch, AuthorUserID: userID, SourceBranch: branch})
	}

	if len(p.Commits) > 0 {
		if err := s.enqueueCommitStats(ctx, team.OrgID); err != nil {
			slog.ErrorContext(ctx, "gitlab: enqueue commit_stats failed", "team_id", team.ID, "error", err)
		}
	}
	return nil
}

func (s *Service) enqueueCommitStats(ctx context.Context, orgID string) error {
	timeout := commitStatsTimeoutMS
	_, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler: jobCommitStats, Priority: jobs.PriorityNormal, Payload: map[string]string{}, OrgID: &orgID, TimeoutMS: &timeout,
	})
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return fmt.Errorf("gitlab: enqueue commit_stats: %w", err)
	}
	return nil
}

func (s *Service) FetchPendingCommitStats(ctx context.Context, limit int) error {
	pending, err := s.repo.ListCommitsPendingStats(ctx, limit)
	if err != nil {
		return fmt.Errorf("gitlab: fetch pending commit stats: %w", err)
	}

	teamCache := map[string]*ProjectTeam{}
	clientCache := map[string]*Client{}

	for _, c := range pending {
		team, ok := teamCache[c.TeamID]
		if !ok {
			t, err := s.repo.GetTeamByID(ctx, c.TeamID)
			if err != nil {
				slog.ErrorContext(ctx, "gitlab: commit_stats: resolve team failed", "team_id", c.TeamID, "error", err)
				continue
			}
			teamCache[c.TeamID] = t
			team = t
		}
		if team.GitlabProjectID == nil {
			continue
		}

		client, ok := clientCache[team.AssignmentID]
		if !ok {
			cl, err := s.clientForTeam(ctx, team.OrgID, team.AssignmentID)
			if err != nil {
				slog.ErrorContext(ctx, "gitlab: commit_stats: resolve client failed", "org_id", team.OrgID, "error", err)
				continue
			}
			clientCache[team.AssignmentID] = cl
			client = cl
		}

		commit, err := client.GetCommit(ctx, *team.GitlabProjectID, c.SHA)
		if err != nil {
			slog.ErrorContext(ctx, "gitlab: commit_stats: get commit failed", "team_id", c.TeamID, "sha", c.SHA, "error", err)
			continue
		}
		additions, deletions := 0, 0
		if commit.Stats != nil {
			additions, deletions = commit.Stats.Additions, commit.Stats.Deletions
		}
		if err := s.repo.UpdateCommitStats(ctx, c.ID, additions, deletions); err != nil {
			slog.ErrorContext(ctx, "gitlab: commit_stats: update stats failed", "commit_id", c.ID, "error", err)
		}
	}
	return nil
}

type mrEventPayload struct {
	ObjectAttributes struct {
		IID          int64  `json:"iid"`
		ID           int64  `json:"id"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		State        string `json:"state"`
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
		URL          string `json:"url"`
		CreatedAt    string `json:"created_at"`

		HeadPipeline *struct {
			Status string `json:"status"`
		} `json:"head_pipeline"`
	} `json:"object_attributes"`
	User struct {
		ID int64 `json:"id"`
	} `json:"user"`
}

func (s *Service) ingestMergeRequestEvent(ctx context.Context, team *ProjectTeam, raw []byte) error {
	var p mrEventPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("decode merge request event: %w", err)
	}
	oa := p.ObjectAttributes

	var authorUserID *string
	if id, err := s.repo.FindUserIDByGitlabUserID(ctx, team.OrgID, p.User.ID); err == nil {
		authorUserID = id
	}

	mrID := oa.ID
	desc := oa.Description
	source := oa.SourceBranch
	target := oa.TargetBranch
	webURL := oa.URL
	authorGLID := p.User.ID

	mr := GitlabMergeRequest{
		OrgID: team.OrgID, TeamID: team.ID, MRIID: oa.IID, MRID: &mrID,
		Title: oa.Title, Description: &desc, State: oa.State,
		SourceBranch: &source, TargetBranch: &target,
		AuthorGitlabUserID: &authorGLID, AuthorUserID: authorUserID,
		WebURL:   &webURL,
		OpenedAt: parseGitlabTime(oa.CreatedAt),
	}
	now := time.Now()
	switch oa.State {
	case MRStateMerged:
		mr.MergedAt = &now
	case MRStateClosed:
		mr.ClosedAt = &now
	}

	upserted, err := s.repo.UpsertMergeRequest(ctx, mr)
	if err != nil {
		return fmt.Errorf("upsert merge request: %w", err)
	}

	if oa.HeadPipeline != nil {
		status := oa.HeadPipeline.Status
		if err := s.repo.UpdateMRPipelineStats(ctx, upserted.ID, &status, nil, nil); err != nil {
			slog.ErrorContext(ctx, "gitlab: update mr pipeline stats failed", "mr_id", upserted.ID, "error", err)
		}
	}

	if err := s.bindMRToCheckpoint(ctx, team, upserted, oa.State); err != nil {
		return fmt.Errorf("bind mr to checkpoint: %w", err)
	}

	mrIID := strconv.FormatInt(oa.IID, 10)
	keys := extractTicketKeys(oa.Title, desc, source)
	s.linkTicketKeys(ctx, team, keys, GitlabRefInfo{
		Kind: GitlabRefKindMR, Ref: mrIID, MergeRequestID: &upserted.ID, MRState: oa.State,
		AuthorUserID: authorUserID, SourceBranch: source,
	})

	if oa.State == MRStateOpened && upserted.AIReviewedAt == nil {
		if err := s.enqueueAIReview(ctx, team.OrgID, upserted.ID); err != nil {
			slog.ErrorContext(ctx, "gitlab: enqueue ai_review_mr failed", "team_id", team.ID, "mr_iid", oa.IID, "error", err)
		}
	}
	return nil
}

type noteEventPayload struct {
	ObjectAttributes struct {
		ID           int64  `json:"id"`
		Note         string `json:"note"`
		NoteableType string `json:"noteable_type"`
	} `json:"object_attributes"`
	MergeRequest *struct {
		IID int64 `json:"iid"`
	} `json:"merge_request"`
	User struct {
		ID int64 `json:"id"`
	} `json:"user"`
}

func (s *Service) ingestNoteEvent(ctx context.Context, team *ProjectTeam, raw []byte) error {
	var p noteEventPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("decode note event: %w", err)
	}
	if p.ObjectAttributes.NoteableType != "MergeRequest" || p.MergeRequest == nil {
		return nil
	}

	mr, err := s.repo.GetMergeRequestByTeamAndIID(ctx, team.ID, p.MergeRequest.IID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return fmt.Errorf("resolve merge request for note: %w", err)
	}

	var reviewerUserID *string
	if id, err := s.repo.FindUserIDByGitlabUserID(ctx, team.OrgID, p.User.ID); err == nil {
		reviewerUserID = id
	}

	kind := ReviewKindComment
	if isApprovalNote(p.ObjectAttributes.Note) {
		kind = ReviewKindApproval
	}
	reviewerGLID := p.User.ID
	body := p.ObjectAttributes.Note

	if err := s.repo.UpsertMRReview(ctx, GitlabMRReview{
		MergeRequestID: mr.ID, ReviewerGitlabUserID: &reviewerGLID, ReviewerUserID: reviewerUserID,
		Kind: kind, NoteID: p.ObjectAttributes.ID, Body: &body,
	}); err != nil {
		return fmt.Errorf("upsert mr review: %w", err)
	}
	if err := s.repo.RecomputeMRApprovals(ctx, mr.ID); err != nil {
		return fmt.Errorf("recompute mr approvals: %w", err)
	}
	if err := s.repo.RecomputeCheckpointApprovals(ctx, mr.ID); err != nil {
		slog.ErrorContext(ctx, "gitlab: recompute checkpoint approvals failed", "mr_id", mr.ID, "error", err)
	}

	if mr.AuthorUserID != nil && reviewerUserID != nil && *reviewerUserID != *mr.AuthorUserID {
		s.notifyUser(ctx, team.OrgID, *mr.AuthorUserID, notifications.New{
			Type:        "gitlab.mr_comment",
			Title:       fmt.Sprintf("New comment on your merge request %q", mr.Title),
			Body:        &body,
			LinkURL:     mr.WebURL,
			EntityType:  strPtr("gitlab_merge_request"),
			EntityID:    &mr.ID,
			ActorUserID: reviewerUserID,
			DedupeKey:   fmt.Sprintf("gitlab.mr_comment:%d", p.ObjectAttributes.ID),
		})
	}
	return nil
}

func isApprovalNote(note string) bool {
	n := strings.ToLower(strings.TrimSpace(note))
	return n == "approved this merge request" || n == "approve" || n == "lgtm" || strings.HasPrefix(n, "/approve")
}

type pipelineEventPayload struct {
	ObjectAttributes struct {
		ID         int64  `json:"id"`
		SHA        string `json:"sha"`
		Ref        string `json:"ref"`
		Status     string `json:"status"`
		Duration   *int   `json:"duration"`
		FinishedAt string `json:"finished_at"`
	} `json:"object_attributes"`

	Builds []struct {
		Name   string `json:"name"`
		Stage  string `json:"stage"`
		Status string `json:"status"`
	} `json:"builds"`

	MergeRequest *struct {
		IID int64 `json:"iid"`
	} `json:"merge_request"`
}

func (s *Service) ingestPipelineEvent(ctx context.Context, team *ProjectTeam, raw []byte) error {
	var p pipelineEventPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("decode pipeline event: %w", err)
	}
	oa := p.ObjectAttributes
	sha, ref := oa.SHA, oa.Ref
	var webURL *string
	if team.GitlabWebURL != nil {
		u := fmt.Sprintf("%s/-/pipelines/%d", *team.GitlabWebURL, oa.ID)
		webURL = &u
	}

	if err := s.repo.UpsertPipeline(ctx, GitlabPipeline{
		OrgID: team.OrgID, TeamID: team.ID, PipelineID: oa.ID,
		SHA: &sha, Ref: &ref, Status: oa.Status, WebURL: webURL,
		DurationSeconds: oa.Duration,
		FinishedAt:      parseGitlabTime(oa.FinishedAt),
	}); err != nil {
		return fmt.Errorf("upsert pipeline: %w", err)
	}

	if err := s.mirrorPipelineToCheckpoint(ctx, team, oa.ID, oa.Status, webURL); err != nil {
		return fmt.Errorf("mirror pipeline to checkpoint: %w", err)
	}

	if p.MergeRequest != nil {
		if mr, err := s.repo.GetMergeRequestByTeamAndIID(ctx, team.ID, p.MergeRequest.IID); err == nil {
			status := oa.Status
			if err := s.repo.UpdateMRPipelineStats(ctx, mr.ID, &status, nil, nil); err != nil {
				slog.ErrorContext(ctx, "gitlab: update mr pipeline stats from pipeline event failed", "mr_id", mr.ID, "error", err)
			}
		} else if !errors.Is(err, ErrNotFound) {
			slog.ErrorContext(ctx, "gitlab: resolve mr for pipeline event failed", "team_id", team.ID, "mr_iid", p.MergeRequest.IID, "error", err)
		}
	}

	s.maybeRefreshPagesURL(ctx, team, oa.Status, p.Builds)
	return nil
}

func (s *Service) maybeRefreshPagesURL(ctx context.Context, team *ProjectTeam, pipelineStatus string, builds []struct {
	Name   string `json:"name"`
	Stage  string `json:"stage"`
	Status string `json:"status"`
}) {
	if pipelineStatus != CIStatusSuccess || team.GitlabProjectID == nil {
		return
	}

	sawPagesJob, pagesJobSucceeded := false, false
	for _, b := range builds {
		if strings.EqualFold(b.Name, "pages") {
			sawPagesJob = true
			if b.Status == CIStatusSuccess {
				pagesJobSucceeded = true
			}
		}
	}
	if sawPagesJob && !pagesJobSucceeded {
		return
	}

	client, err := s.clientForTeam(ctx, team.OrgID, team.AssignmentID)
	if err != nil {
		slog.WarnContext(ctx, "gitlab: refresh pages url: resolve client failed", "team_id", team.ID, "error", err)
		return
	}
	pages, err := client.GetPages(ctx, *team.GitlabProjectID)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			return
		}
		slog.WarnContext(ctx, "gitlab: refresh pages url: get pages failed", "team_id", team.ID, "error", err)
		return
	}
	if pages.URL == "" || (team.PagesURL != nil && *team.PagesURL == pages.URL) {
		return
	}
	if err := s.repo.UpdateTeamPagesURL(ctx, team.ID, pages.URL); err != nil {
		slog.ErrorContext(ctx, "gitlab: refresh pages url: persist failed", "team_id", team.ID, "error", err)
	}
}

type issueEventPayload struct {
	ObjectAttributes struct {
		IID         int64   `json:"iid"`
		ID          int64   `json:"id"`
		Title       string  `json:"title"`
		State       string  `json:"state"`
		MilestoneID *int64  `json:"milestone_id"`
		Weight      *int    `json:"weight"`
		CreatedAt   string  `json:"created_at"`
		ClosedAt    *string `json:"closed_at"`
	} `json:"object_attributes"`
	Assignees []struct {
		ID int64 `json:"id"`
	} `json:"assignees"`
	Labels []struct {
		Title string `json:"title"`
	} `json:"labels"`
}

func (s *Service) ingestIssueEvent(ctx context.Context, team *ProjectTeam, raw []byte) error {
	var p issueEventPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("decode issue event: %w", err)
	}
	oa := p.ObjectAttributes

	issueID := oa.ID
	var assigneeGLID *int64
	if len(p.Assignees) > 0 {
		id := p.Assignees[0].ID
		assigneeGLID = &id
	}
	var assigneeUserID *string
	if assigneeGLID != nil {
		if id, err := s.repo.FindUserIDByGitlabUserID(ctx, team.OrgID, *assigneeGLID); err == nil {
			assigneeUserID = id
		}
	}
	labels := make([]string, 0, len(p.Labels))
	for _, l := range p.Labels {
		labels = append(labels, l.Title)
	}

	var checkpointID *string
	if oa.MilestoneID != nil {
		if cp, err := s.repo.FindCheckpointByMilestone(ctx, team.AssignmentID, *oa.MilestoneID); err == nil {
			checkpointID = &cp.ID
		} else if !errors.Is(err, ErrNotFound) {
			slog.ErrorContext(ctx, "gitlab: resolve checkpoint by milestone failed", "team_id", team.ID, "milestone_id", *oa.MilestoneID, "error", err)
		}
	}

	issue := GitlabIssue{
		OrgID: team.OrgID, TeamID: team.ID, IssueIID: oa.IID, IssueID: &issueID,
		Title: oa.Title, State: oa.State, MilestoneID: oa.MilestoneID, CheckpointID: checkpointID,
		AssigneeGitlabUserID: assigneeGLID, AssigneeUserID: assigneeUserID,
		Weight: oa.Weight, Labels: labels,
		GLCreatedAt: parseGitlabTime(oa.CreatedAt),
	}
	if oa.ClosedAt != nil {
		issue.GLClosedAt = parseGitlabTime(*oa.ClosedAt)
	}
	if err := s.repo.UpsertIssue(ctx, issue); err != nil {
		return fmt.Errorf("upsert issue: %w", err)
	}
	return nil
}

var ticketKeyPattern = regexp.MustCompile(`\b([A-Z]{2,6})-(\d{1,9})\b`)

func extractTicketKeys(texts ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range texts {
		for _, m := range ticketKeyPattern.FindAllString(t, -1) {
			if !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}

func (s *Service) linkTicketKeys(ctx context.Context, team *ProjectTeam, keys []string, info GitlabRefInfo) {
	if s.workItemLinker == nil || len(keys) == 0 {
		return
	}
	for _, key := range keys {
		if err := s.workItemLinker.LinkGitlabRef(ctx, team.OrgID, team.ID, key, info); err != nil {
			slog.ErrorContext(ctx, "gitlab: link ticket key failed", "team_id", team.ID, "key", key, "kind", info.Kind, "error", err)
		}
	}
}

func parseGitlabTime(s string) *time.Time {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05.000Z",
		"2006-01-02 15:04:05 MST",
		"2006-01-02 15:04:05 -0700",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}
