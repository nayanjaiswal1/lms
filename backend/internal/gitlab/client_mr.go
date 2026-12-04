package gitlab

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type MergeRequest struct {
	ID           int64  `json:"id"`
	IID          int64  `json:"iid"`
	ProjectID    int64  `json:"project_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	State        string `json:"state"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	Author       struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	} `json:"author"`
	WebURL    string     `json:"web_url"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	MergedAt  *time.Time `json:"merged_at"`
	ClosedAt  *time.Time `json:"closed_at"`
}

func (c *Client) ListMergeRequests(ctx context.Context, projectID int64, state string) ([]MergeRequest, error) {
	q := url.Values{"per_page": {"100"}}
	if state != "" {
		q.Set("state", state)
	}
	var mrs []MergeRequest
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/merge_requests?%s", projectID, q.Encode()), nil, &mrs); err != nil {
		return nil, fmt.Errorf("gitlab: list merge requests for project %d: %w", projectID, err)
	}
	return mrs, nil
}

func (c *Client) GetMergeRequest(ctx context.Context, projectID, mrIID int64) (*MergeRequest, error) {
	var mr MergeRequest
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/merge_requests/%d", projectID, mrIID), nil, &mr); err != nil {
		return nil, fmt.Errorf("gitlab: get merge request %d on project %d: %w", mrIID, projectID, err)
	}
	return &mr, nil
}

type createMergeRequestRequest struct {
	SourceBranch    string `json:"source_branch"`
	TargetBranch    string `json:"target_branch"`
	Title           string `json:"title"`
	TargetProjectID int64  `json:"target_project_id,omitempty"`
}

func (c *Client) CreateMergeRequest(ctx context.Context, projectID int64, sourceBranch, targetBranch, title string) (*MergeRequest, error) {
	var mr MergeRequest
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/merge_requests", projectID), createMergeRequestRequest{
		SourceBranch: sourceBranch, TargetBranch: targetBranch, Title: title,
	}, &mr); err != nil {
		return nil, fmt.Errorf("gitlab: create merge request on project %d: %w", projectID, err)
	}
	return &mr, nil
}

func (c *Client) CreateCrossForkMergeRequest(ctx context.Context, sourceProjectID int64, sourceBranch string, targetProjectID int64, targetBranch, title string) (*MergeRequest, error) {
	var mr MergeRequest
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/merge_requests", sourceProjectID), createMergeRequestRequest{
		SourceBranch: sourceBranch, TargetBranch: targetBranch, TargetProjectID: targetProjectID, Title: title,
	}, &mr); err != nil {
		return nil, fmt.Errorf("gitlab: create cross-fork merge request from project %d to project %d: %w", sourceProjectID, targetProjectID, err)
	}
	return &mr, nil
}

func (c *Client) MergeMergeRequest(ctx context.Context, projectID, mrIID int64) (*MergeRequest, error) {
	var mr MergeRequest
	if err := c.do(ctx, http.MethodPut, fmt.Sprintf("/projects/%d/merge_requests/%d/merge", projectID, mrIID), nil, &mr); err != nil {
		return nil, fmt.Errorf("gitlab: merge merge request %d on project %d: %w", mrIID, projectID, err)
	}
	return &mr, nil
}

type MRChange struct {
	OldPath     string `json:"old_path"`
	NewPath     string `json:"new_path"`
	Diff        string `json:"diff"`
	NewFile     bool   `json:"new_file"`
	RenamedFile bool   `json:"renamed_file"`
	DeletedFile bool   `json:"deleted_file"`
}

type MRChanges struct {
	MergeRequest
	Changes []MRChange `json:"changes"`
}

func (c *Client) GetMergeRequestChanges(ctx context.Context, projectID, mrIID int64) (*MRChanges, error) {
	var changes MRChanges
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/merge_requests/%d/changes", projectID, mrIID), nil, &changes); err != nil {
		return nil, fmt.Errorf("gitlab: get merge request changes %d on project %d: %w", mrIID, projectID, err)
	}
	return &changes, nil
}

type Note struct {
	ID     int64  `json:"id"`
	Body   string `json:"body"`
	Author struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	} `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	System    bool      `json:"system"`
}

func (c *Client) ListMRNotes(ctx context.Context, projectID, mrIID int64) ([]Note, error) {
	var notes []Note
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/merge_requests/%d/notes?per_page=100", projectID, mrIID), nil, &notes); err != nil {
		return nil, fmt.Errorf("gitlab: list notes for merge request %d on project %d: %w", mrIID, projectID, err)
	}
	return notes, nil
}

type createNoteRequest struct {
	Body string `json:"body"`
}

func (c *Client) CreateMRNote(ctx context.Context, projectID, mrIID int64, body string) (*Note, error) {
	var note Note
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/merge_requests/%d/notes", projectID, mrIID), createNoteRequest{Body: body}, &note); err != nil {
		return nil, fmt.Errorf("gitlab: create note on merge request %d on project %d: %w", mrIID, projectID, err)
	}
	return &note, nil
}

type updateMergeRequestReviewersRequest struct {
	ReviewerIDs []int64 `json:"reviewer_ids"`
}

func (c *Client) SetMergeRequestReviewers(ctx context.Context, projectID, mrIID int64, reviewerGitlabIDs []int64) error {
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/projects/%d/merge_requests/%d", projectID, mrIID),
		updateMergeRequestReviewersRequest{ReviewerIDs: reviewerGitlabIDs}, nil); err != nil {
		return fmt.Errorf("gitlab: set reviewers on merge request %d on project %d: %w", mrIID, projectID, err)
	}
	return nil
}

type ApprovalRule struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	ApprovalsRequired int    `json:"approvals_required"`
}

type createApprovalRuleRequest struct {
	Name              string `json:"name"`
	ApprovalsRequired int    `json:"approvals_required"`
	RuleType          string `json:"rule_type"`
}

func (c *Client) CreateApprovalRule(ctx context.Context, projectID int64, name string, approvalsRequired int) (*ApprovalRule, error) {
	var rule ApprovalRule
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/approval_rules", projectID), createApprovalRuleRequest{
		Name: name, ApprovalsRequired: approvalsRequired, RuleType: "regular",
	}, &rule); err != nil {
		return nil, fmt.Errorf("gitlab: create approval rule on project %d: %w", projectID, err)
	}
	return &rule, nil
}
