package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type ProjectHook struct {
	ID                    int64  `json:"id"`
	URL                   string `json:"url"`
	PushEvents            bool   `json:"push_events"`
	MergeRequestsEvents   bool   `json:"merge_requests_events"`
	PipelineEvents        bool   `json:"pipeline_events"`
	IssuesEvents          bool   `json:"issues_events"`
	NoteEvents            bool   `json:"note_events"`
	JobEvents             bool   `json:"job_events"`
	DeploymentEvents      bool   `json:"deployment_events"`
	EnableSSLVerification bool   `json:"enable_ssl_verification"`
}

type addProjectHookRequest struct {
	URL                   string `json:"url"`
	Token                 string `json:"token"`
	PushEvents            bool   `json:"push_events"`
	MergeRequestsEvents   bool   `json:"merge_requests_events"`
	PipelineEvents        bool   `json:"pipeline_events"`
	IssuesEvents          bool   `json:"issues_events"`
	NoteEvents            bool   `json:"note_events"`
	JobEvents             bool   `json:"job_events"`
	DeploymentEvents      bool   `json:"deployment_events"`
	EnableSSLVerification bool   `json:"enable_ssl_verification"`
}

func (c *Client) AddProjectHook(ctx context.Context, projectID int64, hookURL, token string) (*ProjectHook, error) {
	var hook ProjectHook
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/hooks", projectID), addProjectHookRequest{
		URL: hookURL, Token: token,
		PushEvents: true, MergeRequestsEvents: true, PipelineEvents: true, IssuesEvents: true, NoteEvents: true,
		JobEvents: false, DeploymentEvents: false, EnableSSLVerification: true,
	}, &hook); err != nil {
		return nil, fmt.Errorf("gitlab: add project hook to project %d: %w", projectID, err)
	}
	return &hook, nil
}

func (c *Client) ListProjectHooks(ctx context.Context, projectID int64) ([]ProjectHook, error) {
	var hooks []ProjectHook
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/hooks", projectID), nil, &hooks); err != nil {
		return nil, fmt.Errorf("gitlab: list project hooks for project %d: %w", projectID, err)
	}
	return hooks, nil
}

func (c *Client) DeleteProjectHook(ctx context.Context, projectID, hookID int64) error {
	err := c.do(ctx, http.MethodDelete, fmt.Sprintf("/projects/%d/hooks/%d", projectID, hookID), nil, nil)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("gitlab: delete project hook %d on project %d: %w", hookID, projectID, err)
	}
	return nil
}
