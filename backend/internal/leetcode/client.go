// Package leetcode links a user's LeetCode account and imports the problems they solved there into
// their path progress (paths.MarkSolved), so every sheet containing those problems shows them as solved elsewhere until the user confirms them there.
//
// Two sources:
//   - public GraphQL (username only): the 20 most recent accepted submissions, with dates. Used on
//     link, on "Sync now" and by the hourly auto-sync job (handlers.HandlerLeetcodeSync).
//   - /api/problems/all/ with the user's LEETCODE_SESSION cookie: every solved problem, undated. Used
//     once by a full import. The cookie is sent to leetcode.com in that one request and never stored
//     or logged; it also proves which account it belongs to, which becomes the linked username.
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

	"github.com/mindforge/backend/internal/netguard"
	"github.com/mindforge/backend/internal/paths"
)

const (
	baseURL          = "https://leetcode.com"
	userAgent        = "MindForge/1.0 (+progress sync)"
	requestTimeout   = 20 * time.Second
	maxResponseBytes = 8 << 20 // /api/problems/all/ is ~2 MB for ~4,000 problems
	maxImportedSlugs = 10000
	sessionCookie    = "LEETCODE_SESSION"
)

var (
	ErrUserNotFound   = errors.New("leetcode: user not found")
	ErrSessionInvalid = errors.New("leetcode: session is not signed in")
	ErrUpstream       = errors.New("leetcode: unavailable")
	errSignedOut      = fmt.Errorf("%w: signed out", ErrUpstream)

	// usernameRe matches what LeetCode allows plus "." for old accounts; kept in step with
	// leetcode_accounts_username_check.
	usernameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)
	// sessionRe is the JWT alphabet: no ';', ',', spaces or CR/LF, so the value cannot smuggle other
	// cookies or headers into the request.
	sessionRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	// slugRe filters upstream data before it becomes a topic_tag.
	slugRe = regexp.MustCompile(`^[a-z0-9-]{1,120}$`)
)

const recentACQuery = `query recentAc($username: String!, $limit: Int!) {
  matchedUser(username: $username) { username }
  recentAcSubmissionList(username: $username, limit: $limit) { titleSlug timestamp }
}`

// validSession reports whether s can be a LEETCODE_SESSION value (a JWT, a few hundred bytes).
func validSession(s string) bool {
	return len(s) >= 20 && len(s) <= 4096 && sessionRe.MatchString(s)
}

// recentACLimit is LeetCode's cap for the public recent-accepted list.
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
			// LeetCode answers a bad session with a redirect to the login page; never follow one, so
			// the cookie only ever reaches the URL we built.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		base: baseURL,
	}
}

// recent returns the canonical username and the user's most recent accepted solves (dated).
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

// allSolved returns the session owner's username and every problem they solved (undated).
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

// do sends req and decodes a 200 JSON answer into dst. A redirect, 401 or 403 is errSignedOut (what
// LeetCode answers a bad session with); anything else is ErrUpstream.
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
