package notifications

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
)

const emailSendHandler = "email.send"

const emailJobTimeoutMS = 30000

type emailJobPayload struct {
	Type         string         `json:"type"`
	To           string         `json:"to"`
	ToName       string         `json:"to_name"`
	TemplateData map[string]any `json:"template_data"`
}

type Delivery struct {
	BackendURL        string
	UnsubscribeSecret string
	PushPublicKey     string
}

type Service struct {
	repo         *Repo
	pool         *pgxpool.Pool
	jobsRegistry *jobs.Registry
	delivery     Delivery
}

func NewService(pool *pgxpool.Pool, jobsRegistry *jobs.Registry, delivery Delivery) *Service {
	return &Service{repo: NewRepo(pool), pool: pool, jobsRegistry: jobsRegistry, delivery: delivery}
}

func (s *Service) Notify(ctx context.Context, tx pgx.Tx, n New) error {
	if n.Priority == "" {
		n.Priority = PriorityNormal
	}
	id, err := s.repo.Insert(ctx, tx, n)
	if err != nil {
		return fmt.Errorf("notifications: notify: %w", err)
	}
	if id == "" || (!n.AlsoEmail && s.delivery.PushPublicKey == "") {
		return nil
	}
	target, err := s.repo.deliveryTarget(ctx, tx, n.UserID)
	if err != nil {
		return fmt.Errorf("notifications: notify: %w", err)
	}
	category := Category(n.Type)
	if n.AlsoEmail && target.prefs.Enabled(ChannelEmail, category) {
		if n.UnsubscribeLink == "" && s.delivery.UnsubscribeSecret != "" {
			n.UnsubscribeLink = UnsubscribeURLFor(s.delivery.BackendURL, s.delivery.UnsubscribeSecret, PrefKey(ChannelEmail, category), n.UserID)
		}
		if err := s.enqueueEmail(ctx, n); err != nil {
			return fmt.Errorf("notifications: notify: enqueue email: %w", err)
		}
	}
	if s.delivery.PushPublicKey != "" && target.hasPush && target.prefs.Enabled(ChannelPush, category) {
		if err := s.enqueuePush(ctx, n, id, pushRunAt(time.Now(), target)); err != nil {
			return fmt.Errorf("notifications: notify: enqueue push: %w", err)
		}
	}
	return nil
}

func pushRunAt(now time.Time, t deliveryTarget) *time.Time {
	start, end, ok := t.prefs.QuietHours()
	if !ok {
		return nil
	}
	loc, err := time.LoadLocation(t.timezone)
	if err != nil || t.timezone == "" {
		loc = time.UTC
	}
	until, quiet := QuietUntil(now, loc, start, end)
	if !quiet {
		return nil
	}
	return &until
}

func (s *Service) NotifyMany(ctx context.Context, tx pgx.Tx, base New, userIDs []string) error {
	for _, userID := range userIDs {
		n := base
		n.UserID = userID
		if err := s.Notify(ctx, tx, n); err != nil {
			return fmt.Errorf("notifications.NotifyMany: %w", err)
		}
	}
	return nil
}

func (s *Service) enqueueEmail(ctx context.Context, n New) error {
	email, name, err := s.repo.userContact(ctx, n.UserID)
	if err != nil {
		return fmt.Errorf("notifications.enqueueEmail: %w", err)
	}
	body := n.Title
	if n.Body != nil && *n.Body != "" {
		body = *n.Body
	}
	templateData := map[string]any{"subject": n.Title}
	if n.UnsubscribeLink != "" {
		var headers map[string]string
		body, headers = WithUnsubscribe(body, n.UnsubscribeLink)
		templateData["headers"] = headers
	}
	templateData["body"] = body
	timeout := emailJobTimeoutMS
	orgID := n.OrgID
	_, err = jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler:  emailSendHandler,
		Priority: jobs.PriorityNormal,
		Payload: emailJobPayload{
			Type: "notification", To: email, ToName: name,
			TemplateData: templateData,
		},
		OrgID:     &orgID,
		TimeoutMS: &timeout,
	})
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return fmt.Errorf("enqueue email.send: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, userID string, limit int) ([]Notification, error) {
	notifs, err := s.repo.List(ctx, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("notifications: list: %w", err)
	}
	return notifs, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID string) (int, error) {
	count, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("notifications: unread count: %w", err)
	}
	return count, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, id string) error {
	return s.repo.MarkRead(ctx, userID, id)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *Service) ClearAll(ctx context.Context, userID string) error {
	return s.repo.DeleteAll(ctx, userID)
}

func (s *Service) PushPublicKey() string { return s.delivery.PushPublicKey }

func (s *Service) SavePushSubscription(ctx context.Context, userID string, in PushSubscriptionInput, userAgent string) error {
	return s.repo.upsertPushSubscription(ctx, userID, in, userAgent)
}

func (s *Service) DeletePushSubscription(ctx context.Context, userID, endpoint string) error {
	return s.repo.deletePushSubscription(ctx, userID, endpoint)
}

func DeliveryFrom(cfg *config.Config) Delivery {
	return Delivery{BackendURL: cfg.BackendURL, UnsubscribeSecret: cfg.DigestUnsubscribeSecret, PushPublicKey: cfg.VAPIDPublicKey}
}
