package leetcode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/mindforge/backend/internal/paths"
	"github.com/nayanjaiswal1/kit/netguard"
)

const (
	baseURL          = "https://leetcode.com"
	userAgent        = "MindForge/1.0 (+progress sync)"
	requestTimeout   = 20 * time.Second
	maxResponseBytes = 8 << 20
	maxImportedSlugs = 10000
	sessionCookie    = "LEETCODE_SESSION"
)

var (
	ErrUserNotFound   = errors.New("leetcode: user not found")
	ErrSessionInvalid = errors.New("leetcode: session is not signed in")
	ErrUpstream       = errors.New("leetcode: unavailable")
	errSignedOut      = fmt.Errorf("%w: signed out", ErrUpstream)

	usernameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)

	sessionRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

	slugRe = regexp.MustCompile(`^[a-z0-9-]{1,120}$`)
)

const recentACQuery = `query recentAc($username: String!, $limit: Int!) {
  matchedUser(username: $username) { username }
  recentAcSubmissionList(username: $username, limit: $limit) { titleSlug timestamp }
}`

func validSession(s string) bool {
	return len(s) >= 20 && len(s) <= 4096 && sessionRe.MatchString(s)
}

const recentACLimit = 20

type client struct {
	http *http.Client
	base string
}

func newClient() *client {
	return &client{
		http: &http.Client{
			Timeout:   requestTimeout,
			Transport: netguard.GuardedTransport(requestTimeout),

			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		base: baseURL,
	}
}

func (c *client) recent(ctx context.Context, username string) (string, []paths.ExternalSolve, error) {
	body, err := json.Marshal(map[string]any{
		"query":     recentACQuery,
		"variables": map[string]any{"username": username, "limit": recentACLimit},
	})
	if err != nil {
		return "", nil, fmt.Errorf("leetcode: recent: marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/graphql", bytes.NewReader(body))
	if err != nil {
		return "", nil, fmt.Errorf("leetcode: recent: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	var out struct {
		Data struct {
			MatchedUser *struct {
				Username string `json:"username"`
			} `json:"matchedUser"`
			Recent []struct {
				TitleSlug string `json:"titleSlug"`
				Timestamp string `json:"timestamp"`
			} `json:"recentAcSubmissionList"`
		} `json:"data"`
	}
	if err := c.do(req, &out); err != nil {
		return "", nil, fmt.Errorf("leetcode: recent: %w", err)
	}
	if out.Data.MatchedUser == nil {
		return "", nil, ErrUserNotFound
	}
	var solves []paths.ExternalSolve
	for _, s := range out.Data.Recent {
		secs, err := strconv.ParseInt(s.Timestamp, 10, 64)
		if err != nil || !slugRe.MatchString(s.TitleSlug) {
			continue
		}
		at := time.Unix(secs, 0).UTC()
		solves = append(solves, paths.ExternalSolve{TopicTag: s.TitleSlug, SolvedAt: &at})
	}
	return out.Data.MatchedUser.Username, solves, nil
}

func (c *client) allSolved(ctx context.Context, session string) (string, []paths.ExternalSolve, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/problems/all/", nil)
	if err != nil {
		return "", nil, fmt.Errorf("leetcode: all solved: request: %w", err)
	}
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
	var out struct {
		UserName string `json:"user_name"`
		Pairs    []struct {
			Stat struct {
				Slug string `json:"question__title_slug"`
			} `json:"stat"`
			Status *string `json:"status"`
		} `json:"stat_status_pairs"`
	}
	if err := c.do(req, &out); errors.Is(err, errSignedOut) {
		return "", nil, ErrSessionInvalid
	} else if err != nil {
		return "", nil, fmt.Errorf("leetcode: all solved: %w", err)
	}
	if out.UserName == "" || !usernameRe.MatchString(out.UserName) {
		return "", nil, ErrSessionInvalid
	}
	var solves []paths.ExternalSolve
	for _, p := range out.Pairs {
		if p.Status != nil && *p.Status == "ac" && slugRe.MatchString(p.Stat.Slug) && len(solves) < maxImportedSlugs {
			solves = append(solves, paths.ExternalSolve{TopicTag: p.Stat.Slug})
		}
	}
	return out.UserName, solves, nil
}

func (c *client) do(req *http.Request, dst any) error {
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", c.base)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUpstream, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400, resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("%w: status %d", errSignedOut, resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("%w: read: %w", ErrUpstream, err)
	}
	if len(body) > maxResponseBytes {
		return fmt.Errorf("%w: response over %d bytes", ErrUpstream, maxResponseBytes)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("%w: decode: %w", ErrUpstream, err)
	}
	return nil
}
