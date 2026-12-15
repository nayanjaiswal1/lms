package notifications

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
)

type Notification struct {
	ID          string     `json:"id"`
	OrgID       string     `json:"org_id"`
	UserID      string     `json:"user_id"`
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Body        *string    `json:"body,omitempty"`
	LinkURL     *string    `json:"link_url,omitempty"`
	EntityType  *string    `json:"entity_type,omitempty"`
	EntityID    *string    `json:"entity_id,omitempty"`
	ActorUserID *string    `json:"actor_user_id,omitempty"`
	Priority    string     `json:"priority"`
	DedupeKey   string     `json:"dedupe_key"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type New struct {
	OrgID       string
	UserID      string
	Type        string
	Title       string
	Body        *string
	LinkURL     *string
	EntityType  *string
	EntityID    *string
	ActorUserID *string

	Priority  string
	DedupeKey string
	AlsoEmail bool

	UnsubscribeLink string
}

type ListView struct {
	Notifications []Notification `json:"notifications"`
}

type UnreadCountView struct {
	UnreadCount int `json:"unread_count"`
}

type PushSubscriptionInput struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

type PushEndpointInput struct {
	Endpoint string `json:"endpoint"`
}

type PushConfigView struct {
	Enabled   bool   `json:"enabled"`
	PublicKey string `json:"public_key"`
}

var ErrInvalidSubscription = errors.New("notifications: invalid push subscription")

func validEndpoint(endpoint string) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(endpoint) > 2048 {
		return fmt.Errorf("endpoint must be an https URL of at most 2048 characters: %w", ErrInvalidSubscription)
	}
	return nil
}

func (in PushSubscriptionInput) Validate() error {
	if err := validEndpoint(in.Endpoint); err != nil {
		return err
	}
	if in.Keys.P256dh == "" || len(in.Keys.P256dh) > 200 || in.Keys.Auth == "" || len(in.Keys.Auth) > 100 {
		return fmt.Errorf("keys.p256dh and keys.auth are required: %w", ErrInvalidSubscription)
	}
	return nil
}
