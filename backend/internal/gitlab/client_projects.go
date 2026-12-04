package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

type Project struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Path              string `json:"path"`
	PathWithNamespace string `json:"path_with_namespace"`
	WebURL            string `json:"web_url"`
	Visibility        string `json:"visibility"`
	DefaultBranch     string `json:"default_branch"`
	ImportStatus      string `json:"import_status"`
	Archived          bool   `json:"archived"`
}

type Namespace struct {
	ID       int64  `json:"id"`
	FullPath string `json:"full_path"`
}

func (c *Client) GetNamespace(ctx context.Context, namespaceID int64) (*Namespace, error) {
	var ns Namespace
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/namespaces/%d", namespaceID), nil, &ns); err != nil {
		return nil, fmt.Errorf("gitlab: get namespace %d: %w", namespaceID, err)
	}
	return &ns, nil
}

func (c *Client) GetProject(ctx context.Context, projectID int64) (*Project, error) {
	var p Project
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d", projectID), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: get project %d: %w", projectID, err)
	}
	return &p, nil
}

func (c *Client) GetProjectByPath(ctx context.Context, path string) (*Project, error) {
	var p Project
	if err := c.do(ctx, http.MethodGet, "/projects/"+url.PathEscape(path), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: get project %q: %w", path, err)
	}
	return &p, nil
}

func (c *Client) ForkProject(ctx context.Context, templateProjectID, namespaceID int64, path, name string) (*Project, error) {
	form := url.Values{
		"namespace_id": {fmt.Sprintf("%d", namespaceID)},
		"path":         {path},
		"name":         {name},
	}
	var p Project
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/fork?%s", templateProjectID, form.Encode()), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: fork project %d: %w", templateProjectID, err)
	}
	return &p, nil
}

type createProjectRequest struct {
	Name                 string `json:"name"`
	Path                 string `json:"path"`
	NamespaceID          int64  `json:"namespace_id"`
	Visibility           string `json:"visibility"`
	InitializeWithReadme bool   `json:"initialize_with_readme"`
}

func (c *Client) CreateProject(ctx context.Context, namespaceID int64, name, path, visibility string) (*Project, error) {
	var p Project
	if err := c.doJSON(ctx, http.MethodPost, "/projects", createProjectRequest{
		Name: name, Path: path, NamespaceID: namespaceID, Visibility: visibility, InitializeWithReadme: true,
	}, &p); err != nil {
		return nil, fmt.Errorf("gitlab: create project %q in namespace %d: %w", path, namespaceID, err)
	}
	return &p, nil
}

type updateProjectRequest struct {
	Visibility string `json:"visibility"`
}

func (c *Client) UpdateProject(ctx context.Context, projectID int64, visibility string) (*Project, error) {
	var p Project
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/projects/%d", projectID), updateProjectRequest{Visibility: visibility}, &p); err != nil {
		return nil, fmt.Errorf("gitlab: update project %d: %w", projectID, err)
	}
	return &p, nil
}

type Pages struct {
	URL string `json:"url"`
}

func (c *Client) GetPages(ctx context.Context, projectID int64) (*Pages, error) {
	var p Pages
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/pages", projectID), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: get pages for project %d: %w", projectID, err)
	}
	return &p, nil
}

func (c *Client) ArchiveProject(ctx context.Context, projectID int64) (*Project, error) {
	var p Project
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/archive", projectID), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: archive project %d: %w", projectID, err)
	}
	return &p, nil
}

func (c *Client) UnarchiveProject(ctx context.Context, projectID int64) (*Project, error) {
	var p Project
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/unarchive", projectID), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: unarchive project %d: %w", projectID, err)
	}
	return &p, nil
}

func (c *Client) TransferProject(ctx context.Context, projectID, namespaceID int64) (*Project, error) {
	form := url.Values{"namespace": {fmt.Sprintf("%d", namespaceID)}}
	var p Project
	if err := c.do(ctx, http.MethodPut, fmt.Sprintf("/projects/%d/transfer?%s", projectID, form.Encode()), nil, &p); err != nil {
		return nil, fmt.Errorf("gitlab: transfer project %d to namespace %d: %w", projectID, namespaceID, err)
	}
	return &p, nil
}

func (c *Client) ProtectBranch(ctx context.Context, projectID int64, branch string, pushAccessLevel, mergeAccessLevel int) error {
	form := url.Values{
		"name":               {branch},
		"push_access_level":  {fmt.Sprintf("%d", pushAccessLevel)},
		"merge_access_level": {fmt.Sprintf("%d", mergeAccessLevel)},
	}
	err := c.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%d/protected_branches?%s", projectID, form.Encode()), nil, nil)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			return nil
		}
		return fmt.Errorf("gitlab: protect branch %q on project %d: %w", branch, projectID, err)
	}
	return nil
}
