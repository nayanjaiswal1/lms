package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

type ProjectMember struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	AccessLevel int    `json:"access_level"`
}

func (c *Client) ListProjectMembers(ctx context.Context, projectID int64) ([]ProjectMember, error) {
	var members []ProjectMember
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/members/all?per_page=100", projectID), nil, &members); err != nil {
		return nil, fmt.Errorf("gitlab: list project %d members: %w", projectID, err)
	}
	return members, nil
}

func (c *Client) AddProjectMember(ctx context.Context, projectID, gitlabUserID int64, accessLevel int) error {
	form := url.Values{
		"user_id":      {fmt.Sprintf("%d", gitlabUserID)},
		"access_level": {fmt.Sprintf("%d", accessLevel)},
	}
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/members?%s", projectID, form.Encode()), nil, nil); err != nil {
		return fmt.Errorf("gitlab: add member %d to project %d: %w", gitlabUserID, projectID, err)
	}
	return nil
}

func (c *Client) EditProjectMember(ctx context.Context, projectID, gitlabUserID int64, accessLevel int) error {
	form := url.Values{"access_level": {fmt.Sprintf("%d", accessLevel)}}
	if err := c.do(ctx, http.MethodPut, fmt.Sprintf("/projects/%d/members/%d?%s", projectID, gitlabUserID, form.Encode()), nil, nil); err != nil {
		return fmt.Errorf("gitlab: edit member %d on project %d: %w", gitlabUserID, projectID, err)
	}
	return nil
}

func (c *Client) RemoveProjectMember(ctx context.Context, projectID, gitlabUserID int64) error {
	err := c.do(ctx, http.MethodDelete, fmt.Sprintf("/projects/%d/members/%d", projectID, gitlabUserID), nil, nil)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("gitlab: remove member %d from project %d: %w", gitlabUserID, projectID, err)
	}
	return nil
}

func (c *Client) GetUserByUsername(ctx context.Context, username string) (*GitlabUser, error) {
	var users []GitlabUser
	if err := c.do(ctx, http.MethodGet, "/users?username="+url.QueryEscape(username), nil, &users); err != nil {
		return nil, fmt.Errorf("gitlab: get user by username %q: %w", username, err)
	}
	if len(users) == 0 {
		return nil, fmt.Errorf("gitlab: user %q not found", username)
	}
	return &users[0], nil
}
