package notifications

import "time"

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
