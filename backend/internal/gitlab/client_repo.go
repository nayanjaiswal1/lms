package gitlab

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Commit struct {
	ID           string       `json:"id"`
	ShortID      string       `json:"short_id"`
	Title        string       `json:"title"`
	Message      string       `json:"message"`
	AuthorName   string       `json:"author_name"`
	AuthorEmail  string       `json:"author_email"`
	AuthoredDate string       `json:"authored_date"`
	Stats        *CommitStats `json:"stats"`
}

type CommitStats struct {
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
	Total     int `json:"total"`
}

func (c *Client) ListCommits(ctx context.Context, projectID int64, branch, since string) ([]Commit, error) {
	q := url.Values{"per_page": {"100"}}
	if branch != "" {
		q.Set("ref_name", branch)
	}
	if since != "" {
		q.Set("since", since)
	}
	var commits []Commit
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/repository/commits?%s", projectID, q.Encode()), nil, &commits); err != nil {
		return nil, fmt.Errorf("gitlab: list commits for project %d: %w", projectID, err)
	}
	return commits, nil
}

func (c *Client) GetCommit(ctx context.Context, projectID int64, sha string) (*Commit, error) {
	var commit Commit
	path := fmt.Sprintf("/projects/%d/repository/commits/%s?stats=true", projectID, url.PathEscape(sha))
	if err := c.do(ctx, http.MethodGet, path, nil, &commit); err != nil {
		return nil, fmt.Errorf("gitlab: get commit %s on project %d: %w", sha, projectID, err)
	}
	return &commit, nil
}

type Branch struct {
	Name      string `json:"name"`
	Commit    Commit `json:"commit"`
	Protected bool   `json:"protected"`
}

func (c *Client) GetBranch(ctx context.Context, projectID int64, branch string) (*Branch, error) {
	var b Branch
	path := fmt.Sprintf("/projects/%d/repository/branches/%s", projectID, url.PathEscape(branch))
	if err := c.do(ctx, http.MethodGet, path, nil, &b); err != nil {
		return nil, fmt.Errorf("gitlab: get branch %q on project %d: %w", branch, projectID, err)
	}
	return &b, nil
}

type CompareResult struct {
	Commits []Commit `json:"commits"`
	Diffs   []struct {
		OldPath string `json:"old_path"`
		NewPath string `json:"new_path"`
	} `json:"diffs"`
}

func (c *Client) Compare(ctx context.Context, projectID int64, from, to string) (*CompareResult, error) {
	q := url.Values{"from": {from}, "to": {to}}
	var res CompareResult
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%d/repository/compare?%s", projectID, q.Encode()), nil, &res); err != nil {
		return nil, fmt.Errorf("gitlab: compare %s..%s on project %d: %w", from, to, projectID, err)
	}
	return &res, nil
}

func (c *Client) DownloadArchive(ctx context.Context, projectID int64, sha string) ([]byte, error) {
	path := fmt.Sprintf("/projects/%d/repository/archive.tar.gz", projectID)
	if sha != "" {
		path += "?sha=" + url.QueryEscape(sha)
	}
	resp, body, err := c.doOnce(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("gitlab: download archive for project %d: %w", projectID, err)
	}
	if resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(body))}
	}
	return body, nil
}
