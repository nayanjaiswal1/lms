package mentoring

import (
	"time"

	"github.com/mindforge/backend/internal/tickets"
)

const (
	ProviderStub     = "stub"
	ProviderStripe   = "stripe"
	ProviderRazorpay = "razorpay"
)

const (
	PurchaseStatusPending   = "pending"
	PurchaseStatusCompleted = "completed"
	PurchaseStatusFailed    = "failed"
	PurchaseStatusRefunding = "refunding"
	PurchaseStatusRefunded  = "refunded"
)

const (
	TicketStatusOpen     = tickets.StatusOpen
	TicketStatusAssigned = tickets.StatusAssigned
	TicketStatusClosed   = tickets.StatusClosed
)

const (
	ReportReasonUnresponsive          = "unresponsive"
	ReportReasonInappropriateBehavior = "inappropriate_behavior"
	ReportReasonUnqualified           = "unqualified"
	ReportReasonOther                 = "other"
)

const (
	ReportStatusOpen      = "open"
	ReportStatusReviewing = "reviewing"
	ReportStatusResolved  = "resolved"
	ReportStatusDismissed = "dismissed"
)

var validReportReasons = map[string]struct{}{
	ReportReasonUnresponsive:          {},
	ReportReasonInappropriateBehavior: {},
	ReportReasonUnqualified:           {},
	ReportReasonOther:                 {},
}

func IsValidReportReason(reason string) bool {
	_, ok := validReportReasons[reason]
	return ok
}

var validReportResolutions = map[string]struct{}{
	ReportStatusResolved:  {},
	ReportStatusDismissed: {},
}

func IsValidReportResolution(status string) bool {
	_, ok := validReportResolutions[status]
	return ok
}

type Purchase struct {
	ID            string    `json:"id"`
	OrgID         string    `json:"org_id"`
	UserID        string    `json:"user_id"`
	CourseID      string    `json:"course_id"`
	AmountCents   int       `json:"amount_cents"`
	DiscountCents int       `json:"discount_cents"`
	Currency      string    `json:"currency"`
	Provider      string    `json:"provider"`
	ProviderRef   string    `json:"provider_ref"`
	PaymentRef    *string   `json:"payment_ref"`
	CouponID      *string   `json:"coupon_id"`
	Status        string    `json:"status"`
	ReceiptNumber *string   `json:"receipt_number"`
	PurchasedAt   time.Time `json:"purchased_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Country             *string `json:"country"`
	AppliedPPPPercent   int     `json:"applied_ppp_percent"`
	OriginalAmountCents *int    `json:"original_amount_cents"`
	DiscountType        *string `json:"discount_type"`
	FailureReason       *string `json:"failure_reason"`
	ProductType         string  `json:"product_type"`
	TaxCents            int     `json:"tax_cents"`
}

const productCourse = "course"

type Report struct {
	ID             string     `json:"id"`
	OrgID          string     `json:"org_id"`
	MentorID       string     `json:"mentor_id"`
	ReporterID     string     `json:"reporter_id"`
	TicketID       *string    `json:"ticket_id"`
	Reason         string     `json:"reason"`
	Description    string     `json:"description"`
	Status         string     `json:"status"`
	ResolvedBy     *string    `json:"resolved_by"`
	ResolutionNote *string    `json:"resolution_note"`
	ResolvedAt     *time.Time `json:"resolved_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

const (
	ChangeRequestStatusPending  = "pending"
	ChangeRequestStatusApproved = "approved"
	ChangeRequestStatusDenied   = "denied"
)

type ChangeRequest struct {
	ID          string     `json:"id"`
	OrgID       string     `json:"org_id"`
	TicketID    string     `json:"ticket_id"`
	StudentID   string     `json:"student_id"`
	StudentName *string    `json:"student_name"`
	Reason      string     `json:"reason"`
	Status      string     `json:"status"`
	ReviewedBy  *string    `json:"reviewed_by"`
	ReviewNote  *string    `json:"review_note"`
	ReviewedAt  *time.Time `json:"reviewed_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type MentorDirectoryEntry struct {
	UserID            string    `json:"user_id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	AvatarURL         *string   `json:"avatar_url"`
	MenteeCount       int       `json:"mentee_count"`
	AvgRating         *float64  `json:"avg_rating"`
	RatingCount       int       `json:"rating_count"`
	Bio               *string   `json:"bio"`
	CurrentRole       *string   `json:"current_role"`
	YearsOfExperience *int16    `json:"years_of_experience"`
	Skills            []string  `json:"skills"`
	JoinedAt          time.Time `json:"joined_at"`
}

type MentorProfile struct {
	UserID               string     `json:"user_id"`
	Name                 string     `json:"name"`
	Email                string     `json:"email"`
	AvatarURL            *string    `json:"avatar_url"`
	MenteeCount          int        `json:"mentee_count"`
	AvgRating            *float64   `json:"avg_rating"`
	RatingCount          int        `json:"rating_count"`
	Bio                  *string    `json:"bio"`
	CurrentRole          *string    `json:"current_role"`
	YearsOfExperience    *int16     `json:"years_of_experience"`
	Skills               []string   `json:"skills"`
	JoinedAt             time.Time  `json:"joined_at"`
	Verified             bool       `json:"verified"`
	VerifiedAt           *time.Time `json:"verified_at"`
	AvgResponseMinutes   *float64   `json:"avg_response_minutes"`
	TotalMentorshipHours *float64   `json:"total_mentorship_hours"`
	PercentileRank       *float64   `json:"percentile_rank"`
	LastActiveAt         *time.Time `json:"last_active_at"`
	LinkedIn             *string    `json:"linkedin"`
	GitHub               *string    `json:"github"`
	Portfolio            *string    `json:"portfolio"`
}

type MentorConversation struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	StudentID string    `json:"student_id"`
	MentorID  string    `json:"mentor_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DirectMessage struct {
	ID             string     `json:"id"`
	OrgID          string     `json:"org_id"`
	ConversationID string     `json:"conversation_id"`
	SenderID       string     `json:"sender_id"`
	Body           string     `json:"body"`
	CreatedAt      time.Time  `json:"created_at"`
	ReadAt         *time.Time `json:"read_at"`
}
