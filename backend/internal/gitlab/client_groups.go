package gitlab

import (
	"context"
	"fmt"
	"net/http"
)

type Group struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	FullPath   string `json:"full_path"`
	WebURL     string `json:"web_url"`
	Visibility string `json:"visibility"`
}

type createGroupRequest struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	ParentID   int64  `json:"parent_id"`
	Visibility string `json:"visibility"`
}

func (c *Client) CreateGroup(ctx context.Context, name, path string, parentID int64, visibility string) (*Group, error) {
	var g Group
	if err := c.doJSON(ctx, http.MethodPost, "/groups", createGroupRequest{
		Name: name, Path: path, ParentID: parentID, Visibility: visibility,
	}, &g); err != nil {
		return nil, fmt.Errorf("gitlab: create group: %w", err)
	}
	return &g, nil
}

func (c *Client) GetGroup(ctx context.Context, groupID int64) (*Group, error) {
	var g Group
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/groups/%d", groupID), nil, &g); err != nil {
		return nil, fmt.Errorf("gitlab: get group %d: %w", groupID, err)
	}
	return &g, nil
}

type Milestone struct {
	ID    int64  `json:"id"`
	IID   int64  `json:"iid"`
	Title string `json:"title"`
	State string `json:"state"`
}

type createGroupMilestoneRequest struct {
	Title   string `json:"title"`
	DueDate string `json:"due_date,omitempty"`
}

func (c *Client) CreateGroupMilestone(ctx context.Context, groupID int64, title string, dueDate *string) (*Milestone, error) {
	req := createGroupMilestoneRequest{Title: title}
	if dueDate != nil {
		req.DueDate = *dueDate
	}
	var m Milestone
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/groups/%d/milestones", groupID), req, &m); err != nil {
		return nil, fmt.Errorf("gitlab: create group milestone on group %d: %w", groupID, err)
	}
	return &m, nil
}
