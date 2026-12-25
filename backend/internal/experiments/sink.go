package experiments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
)

const (
	HandlerCapture = "analytics.capture"

	eventExposed   = "experiment_exposed"
	captureTimeout = 10 * time.Second
	captureRetries = 5
)

type capture struct {
	Event      string            `json:"event"`
	DistinctID string            `json:"distinct_id"`
	Properties map[string]string `json:"properties"`
	Timestamp  time.Time         `json:"timestamp"`
}

type QueueSink struct{ key []byte }

func NewSink(posthogKey, secret string) Sink {
	if posthogKey == "" {
		return nil
	}
	return QueueSink{key: []byte(secret)}
}

func (s QueueSink) ExposedTx(ctx context.Context, tx pgx.Tx, userID, key, variant string) error {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte("analytics:" + userID))
	payload, err := json.Marshal(capture{Event: eventExposed, DistinctID: hex.EncodeToString(mac.Sum(nil)[:16]),
		Properties: map[string]string{"experiment": key, "variant": variant}, Timestamp: time.Now().UTC()})
	if err != nil {
		return fmt.Errorf("experiments: encode event: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO jobs (handler, payload, priority, max_retries) VALUES ($1, $2, $3, $4)`,
		HandlerCapture, payload, jobs.PriorityBackground, captureRetries); err != nil {
		return fmt.Errorf("experiments: queue event: %w", err)
	}
	return nil
}

type CaptureHandler struct {
	apiKey, url string
	client      *http.Client
}

func NewCaptureHandler(apiKey, host string) *CaptureHandler {
	return &CaptureHandler{apiKey: apiKey, url: strings.TrimRight(host, "/") + "/capture/", client: &http.Client{Timeout: captureTimeout}}
}

func (h *CaptureHandler) Handle(ctx context.Context, job jobs.Job) error {
	var c capture
	if err := json.Unmarshal(job.Payload, &c); err != nil {
		return fmt.Errorf("experiments: decode event: %w", err)
	}
	body, err := json.Marshal(struct {
		APIKey string `json:"api_key"`
		capture
	}{h.apiKey, c})
	if err != nil {
		return fmt.Errorf("experiments: encode event: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("experiments: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("experiments: send event: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("experiments: analytics answered %d", resp.StatusCode)
	}
	return nil
}
