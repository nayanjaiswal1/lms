package sessions

import "time"

const (
	StatusScheduled = "scheduled"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
	StatusNoShow    = "no_show"
)

const (
	ReasonPurchase           = "purchase"
	ReasonAdminGrant         = "admin_grant"
	ReasonAdminRevoke        = "admin_revoke"
	ReasonBooking            = "booking"
	ReasonCancellationRefund = "cancellation_refund"
	ReasonPurchaseReversal   = "purchase_reversal"
	ReasonOfflinePayment     = "offline_payment"
)

const (
	RoleStudent = "student"
	RoleMentor  = "mentor"
)

const (
	PurchaseStatusPending   = "pending"
	PurchaseStatusCompleted = "completed"
	PurchaseStatusFailed    = "failed"
	PurchaseStatusRefunding = "refunding"
	PurchaseStatusRefunded  = "refunded"
)

const PermissionManageRefunds = "payments.manage_refunds"

const PermissionManageBooking = "mentoring.manage_session_booking"

const PermissionHostSessions = "mentoring.view_students"

const FeatureKey = "session_booking"

type Config struct {
	OrgID                 string    `json:"org_id"`
	Enabled               bool      `json:"enabled"`
	RequireCredits        bool      `json:"require_credits"`
	CancelCutoffHours     int       `json:"cancel_cutoff_hours"`
	MinNoticeHours        int       `json:"min_notice_hours"`
	BookingHorizonDays    int       `json:"booking_horizon_days"`
	MaxUpcomingPerStudent int       `json:"max_upcoming_per_student"`
	DefaultDuration       int       `json:"default_duration_minutes"`
	MeetingURL            string    `json:"meeting_url"`
	PaymentNote           string    `json:"payment_note"`
	UpdatedAt             time.Time `json:"updated_at"`
}

func DefaultConfig(orgID string) Config {
	return Config{
		OrgID:                 orgID,
		Enabled:               true,
		RequireCredits:        false,
		CancelCutoffHours:     12,
		MinNoticeHours:        2,
		BookingHorizonDays:    60,
		MaxUpcomingPerStudent: 3,
		DefaultDuration:       30,
	}
}

type AvailabilityRule struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	MentorID    string    `json:"mentor_id"`
	Weekday     int       `json:"weekday"`
	StartMinute int       `json:"start_minute"`
	EndMinute   int       `json:"end_minute"`
	SlotMinutes int       `json:"slot_minutes"`
	Timezone    string    `json:"timezone"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AvailabilityException struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	MentorID    string    `json:"mentor_id"`
	OnDate      string    `json:"on_date"`
	StartMinute *int      `json:"start_minute"`
	EndMinute   *int      `json:"end_minute"`
	IsBlocked   bool      `json:"is_blocked"`
	SlotMinutes int       `json:"slot_minutes"`
	Timezone    string    `json:"timezone"`
	Note        *string   `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}

type Slot struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Taken    bool      `json:"taken"`
}

type Session struct {
	ID              string     `json:"id"`
	OrgID           string     `json:"org_id"`
	MentorID        string     `json:"mentor_id"`
	StudentID       *string    `json:"student_id"`
	GroupID         *string    `json:"group_id"`
	Title           string     `json:"title"`
	Agenda          *string    `json:"agenda"`
	StartsAt        time.Time  `json:"starts_at"`
	EndsAt          time.Time  `json:"ends_at"`
	Status          string     `json:"status"`
	BookedBy        string     `json:"booked_by"`
	MeetingURL      *string    `json:"meeting_url"`
	CalendarEventID *string    `json:"calendar_event_id"`
	MeetingProvider *string    `json:"meeting_provider"`
	LinkStatus      *string    `json:"link_status"`
	LinkError       string     `json:"link_error"`
	CancelledBy     *string    `json:"cancelled_by"`
	CancelledAt     *time.Time `json:"cancelled_at"`
	CancelReason    *string    `json:"cancel_reason"`
	CompletedAt     *time.Time `json:"completed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	MentorName  *string `json:"mentor_name,omitempty"`
	StudentName *string `json:"student_name,omitempty"`
	GroupName   *string `json:"group_name,omitempty"`
}

type Feedback struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id"`
	AuthorID   string    `json:"author_id"`
	AuthorRole string    `json:"author_role"`
	Rating     int       `json:"rating"`
	Comment    *string   `json:"comment"`
	AuthorName *string   `json:"author_name,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Notes struct {
	SessionID        string    `json:"session_id"`
	MentorID         string    `json:"mentor_id"`
	Body             string    `json:"body"`
	VisibleToStudent bool      `json:"visible_to_student"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CreditPack struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Sessions    int       `json:"sessions"`
	PriceCents  int       `json:"price_cents"`
	Currency    string    `json:"currency"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID        string    `json:"id"`
	Delta     int       `json:"delta"`
	Reason    string    `json:"reason"`
	SessionID *string   `json:"session_id"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`

	AmountCents *int    `json:"amount_cents"`
	Currency    *string `json:"currency"`
}

type Host struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PackPurchase struct {
	ID          string `json:"id"`
	OrgID       string `json:"org_id"`
	UserID      string `json:"user_id"`
	PackID      string `json:"pack_id"`
	Sessions    int    `json:"sessions"`
	AmountCents int    `json:"amount_cents"`
	Currency    string `json:"currency"`
	Provider    string `json:"provider"`
	ProviderRef string `json:"provider_ref"`
	PaymentRef  string `json:"-"`
	Status      string `json:"status"`
}

type MenteeProgress struct {
	StudentID       string     `json:"student_id"`
	StudentName     *string    `json:"student_name"`
	TotalSessions   int        `json:"total_sessions"`
	CompletedCount  int        `json:"completed_count"`
	CancelledCount  int        `json:"cancelled_count"`
	NoShowCount     int        `json:"no_show_count"`
	FirstSessionAt  *time.Time `json:"first_session_at"`
	LastSessionAt   *time.Time `json:"last_session_at"`
	AvgRatingGiven  *float64   `json:"avg_rating_given"`
	UpcomingSession *Session   `json:"upcoming_session"`
	Sessions        []Session  `json:"sessions"`
}
