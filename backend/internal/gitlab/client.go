package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/netguard"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    netguard.NewHTTPClient(15 * time.Second),
	}
}

type APIError struct {
	StatusCode int
	Message    string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("gitlab api: status %d: %s", e.StatusCode, e.Message)
}

const maxRetries = 3

func (c *Client) do(ctx context.Context, method, path string, reqBody []byte, out any) error {
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return fmt.Errorf("gitlab: request %s %s: %w", method, path, ctx.Err())
			case <-time.After(retryAfterDelay(lastErr, attempt)):
			}
		}

		resp, body, err := c.doOnce(ctx, method, path, reqBody)
		if err != nil {
			return fmt.Errorf("gitlab.do: %w", err)
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt < maxRetries {
			lastErr = &APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(body)), RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
			continue
		}
		if resp.StatusCode >= 300 {
			return &APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(body)), RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
		}
		if out == nil || len(body) == 0 {
			return nil
		}
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("gitlab: decode response %s %s: %w", method, path, err)
		}
		return nil
	}
	return lastErr
}

func (c *Client) doOnce(ctx context.Context, method, path string, reqBody []byte) (*http.Response, []byte, error) {
	var reader io.Reader
	if reqBody != nil {
		reader = bytes.NewReader(reqBody)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+"/api/v4"+path, reader)
	if err != nil {
		return nil, nil, fmt.Errorf("gitlab: build request %s %s: %w", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("gitlab: request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("gitlab: read response body %s %s: %w", method, path, err)
	}
	return resp, body, nil
}

func retryAfterDelay(lastErr error, attempt int) time.Duration {
	var apiErr *APIError
	if ae, ok := lastErr.(*APIError); ok {
		apiErr = ae
	}
	if apiErr != nil && apiErr.RetryAfter > 0 {
		return apiErr.RetryAfter
	}
	return time.Duration(attempt) * 500 * time.Millisecond
}

func parseRetryAfter(header string) time.Duration {
	if header == "" {
		return 0
	}
	if secs, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return 0
}

type GitlabUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

func (c *Client) VerifyUser(ctx context.Context) (*GitlabUser, error) {
	var u GitlabUser
	if err := c.do(ctx, http.MethodGet, "/user", nil, &u); err != nil {
		return nil, fmt.Errorf("gitlab: verify user: %w", err)
	}
	return &u, nil
}

type InstanceMetadata struct {
	Version    string `json:"version"`
	Enterprise bool   `json:"enterprise"`
}

type GitlabLicense struct {
	Plan string `json:"plan"`
}

func (c *Client) DetectTier(ctx context.Context) (string, error) {
	var meta InstanceMetadata
	if err := c.do(ctx, http.MethodGet, "/metadata", nil, &meta); err != nil {
		return "", fmt.Errorf("gitlab: detect tier: %w", err)
	}
	if !meta.Enterprise {
		return TierFree, nil
	}
	if tier, ok := c.detectEnterpriseTier(ctx); ok {
		return tier, nil
	}
	return TierPremium, nil
}

func (c *Client) detectEnterpriseTier(ctx context.Context) (tier string, ok bool) {
	var lic GitlabLicense
	if err := c.do(ctx, http.MethodGet, "/license", nil, &lic); err != nil {
		return "", false
	}
	return planToTier(lic.Plan)
}

func planToTier(plan string) (tier string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "ultimate":
		return TierUltimate, true
	case "premium":
		return TierPremium, true
	default:
		return "", false
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var body []byte
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("gitlab: encode request body %s %s: %w", method, path, err)
		}
		body = b
	}
	return c.do(ctx, method, path, body, out)
}
