package tickets

import "time"

const (
	KindSupport    = "support"
	KindMentorship = "mentorship"
)

const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusAssigned   = "assigned"
	StatusResolved   = "resolved"
	StatusClosed     = "closed"
)

var validStatus = map[string]map[string]bool{
	KindSupport: {
		StatusOpen: true, StatusInProgress: true, StatusResolved: true, StatusClosed: true,
	},
	KindMentorship: {
		StatusOpen: true, StatusAssigned: true, StatusClosed: true,
	},
}

func IsValidStatus(kind, status string) bool {
	return validStatus[kind][status]
}

const (
	CategoryTechnical     = "technical"
	CategoryBilling       = "billing"
	CategoryAccount       = "account"
	CategoryCourseContent = "course_content"
	CategoryOther         = "other"
)

var validCategories = map[string]struct{}{
	CategoryTechnical:     {},
	CategoryBilling:       {},
	CategoryAccount:       {},
	CategoryCourseContent: {},
	CategoryOther:         {},
}

func IsValidCategory(category string) bool {
	_, ok := validCategories[category]
	return ok
}

const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
)

var validPriorities = map[string]struct{}{
	PriorityLow:    {},
	PriorityNormal: {},
	PriorityHigh:   {},
}

func IsValidPriority(priority string) bool {
	_, ok := validPriorities[priority]
	return ok
}

var threadType = map[string]string{
	KindSupport:    "support_ticket",
	KindMentorship: "mentor_ticket",
}

var ManagePermission = map[string]string{
	KindSupport:    "support.manage",
	KindMentorship: "mentoring.assign_tickets",
}

var QueuePermission = map[string]string{
	KindSupport:    "support.manage",
	KindMentorship: "mentoring.view_tickets",
}

type Ticket struct {
	ID              string     `json:"id"`
	OrgID           string     `json:"org_id"`
	Kind            string     `json:"kind"`
	RequesterID     string     `json:"requester_id"`
	CourseID        *string    `json:"course_id"`
	PurchaseID      *string    `json:"purchase_id"`
	Subject         *string    `json:"subject"`
	Category        *string    `json:"category"`
	Priority        *string    `json:"priority"`
	Status          string     `json:"status"`
	AssignedTo      *string    `json:"assigned_to"`
	AssignedAt      *time.Time `json:"assigned_at"`
	EscalationLevel int        `json:"escalation_level"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	ClosedAt        *time.Time `json:"closed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	RequesterName   *string    `json:"requester_name"`
	AssigneeName    *string    `json:"assignee_name"`
	CourseTitle     *string    `json:"course_title"`
}

type Message struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	TicketID  string    `json:"ticket_id"`
	SenderID  string    `json:"sender_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type TicketDetail struct {
	Ticket
	Messages []Message `json:"messages"`
}

type Filter struct {
	Kind        string
	Status      *string
	RequesterID *string
	AssignedTo  *string
}
