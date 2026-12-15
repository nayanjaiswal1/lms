package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
)

const (
	PushSendHandler = "push.send"

	pushTTLSeconds   = 24 * 60 * 60
	pushJobTimeoutMS = 30000
	maxPushErrorLen  = 300
)

type pushJobPayload struct {
	UserID string `json:"user_id"`
	Title  string `json:"title"`
	Body   string `json:"body,omitempty"`
	URL    string `json:"url,omitempty"`
	Tag    string `json:"tag"`
}

type pushMessage struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	URL   string `json:"url,omitempty"`
	Tag   string `json:"tag"`
}

type PushSender struct {
	repo       *Repo
	publicKey  string
	privateKey string
	subscriber string
	client     webpush.HTTPClient
}

func NewPushSender(pool *pgxpool.Pool, publicKey, privateKey, subject string) *PushSender {
	return &PushSender{
		repo: NewRepo(pool), publicKey: publicKey, privateKey: privateKey,
		subscriber: strings.TrimPrefix(subject, "mailto:"),
		client:     &http.Client{Timeout: 15 * time.Second},
	}
}

type pushOutcome int

const (
	pushDelivered pushOutcome = iota
	pushGone
	pushRejected
	pushRetry
)

func classifyPush(status int) pushOutcome {
	switch {
	case status >= 200 && status < 300:
		return pushDelivered
	case status == http.StatusNotFound || status == http.StatusGone:
		return pushGone
	case status == http.StatusTooManyRequests || status >= 500:
		return pushRetry
	default:
		return pushRejected
	}
}

func (p *PushSender) Handle(ctx context.Context, job jobs.Job) error {
	var payload pushJobPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return jobs.Permanent(fmt.Errorf("push.send: decode payload: %w", err))
	}
	subs, err := p.repo.activePushSubscriptions(ctx, payload.UserID)
	if err != nil {
		return fmt.Errorf("push.send: %w", err)
	}
	msg, err := json.Marshal(pushMessage{Title: payload.Title, Body: payload.Body, URL: payload.URL, Tag: payload.Tag})
	if err != nil {
		return jobs.Permanent(fmt.Errorf("push.send: encode message: %w", err))
	}
	var retryErr error
	for _, sub := range subs {
		outcome, detail := p.send(ctx, msg, sub)
		if outcome == pushDelivered {
			continue
		}
		if err := p.repo.recordPushFailure(ctx, sub.ID, outcome == pushGone, truncate(detail, maxPushErrorLen)); err != nil {
			return fmt.Errorf("push.send: %w", err)
		}
		if outcome == pushRetry {
			retryErr = errors.Join(retryErr, errors.New(detail))
		}
	}
	if retryErr != nil {
		return fmt.Errorf("push.send: retryable failure: %w", retryErr)
	}
	return nil
}

func (p *PushSender) send(ctx context.Context, msg []byte, sub pushSubscription) (pushOutcome, string) {
	resp, err := webpush.SendNotificationWithContext(ctx, msg, &webpush.Subscription{
		Endpoint: sub.Endpoint, Keys: webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		HTTPClient: p.client, Subscriber: p.subscriber,
		VAPIDPublicKey: p.publicKey, VAPIDPrivateKey: p.privateKey,
		TTL: pushTTLSeconds, Urgency: webpush.UrgencyNormal,
	})
	if err != nil {
		slog.WarnContext(ctx, "push.send: request failed", "subscription_id", sub.ID, "error", err)
		return pushRetry, err.Error()
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return classifyPush(resp.StatusCode), fmt.Sprintf("push service returned %d", resp.StatusCode)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func (s *Service) enqueuePush(ctx context.Context, n New, tag string, runAt *time.Time) error {
	payload := pushJobPayload{UserID: n.UserID, Title: n.Title, Tag: tag}
	if n.Body != nil {
		payload.Body = *n.Body
	}
	if n.LinkURL != nil {
		payload.URL = *n.LinkURL
	}
	timeout := pushJobTimeoutMS
	orgID := n.OrgID
	_, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler: PushSendHandler, Priority: jobs.PriorityNormal, Payload: payload,
		RunAt: runAt, OrgID: &orgID, TimeoutMS: &timeout,
	})
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return fmt.Errorf("enqueue push.send: %w", err)
	}
	return nil
}
