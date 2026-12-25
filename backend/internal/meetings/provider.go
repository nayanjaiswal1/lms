package meetings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	ProviderGoogle = "google_meet"
	ProviderZoom   = "zoom"

	apiTimeout      = 15 * time.Second
	maxResponseSize = 4 << 20
)

type Meeting struct {
	SessionID string
	Title     string
	Agenda    string
	StartsAt  time.Time
	EndsAt    time.Time
	Attendees []string
}

type Remote struct {
	ID  string
	URL string
}

type Provider interface {
	Ensure(ctx context.Context, api *API, m Meeting, remoteID string) (Remote, error)
	Remove(ctx context.Context, api *API, sessionID, remoteID string) error
}

type API struct {
	client *http.Client
	token  string
}

type StatusError struct{ Status int }

func (e *StatusError) Error() string {
	return "meetings: provider answered " + strconv.Itoa(e.Status)
}

func hasStatus(err error, statuses ...int) bool {
	var se *StatusError
	if !errors.As(err, &se) {
		return false
	}
	for _, s := range statuses {
		if se.Status == s {
			return true
		}
	}
	return false
}

func (a *API) call(ctx context.Context, method, url string, in, out any) error {
	var body io.Reader = http.NoBody
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("meetings: encode request: %w", err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return fmt.Errorf("meetings: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("meetings: call provider: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return fmt.Errorf("meetings: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &StatusError{Status: resp.StatusCode}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("meetings: decode response: %w", err)
	}
	return nil
}
