package calendar

import "time"

const (
	EventTypeMentorSession = "mentor_session"
	EventTypeLiveClass     = "live_class"
	EventTypeDeadline      = "deadline"
	EventTypeCustom        = "custom"
	EventTypeTask          = "task"
	EventTypeAssessment    = "assessment"
	EventTypeGroup         = "group"
	EventTypeCourse        = "course"
	EventTypeLesson        = "lesson"
)

var validEventTypes = map[string]struct{}{
	EventTypeMentorSession: {},
	EventTypeLiveClass:     {},
	EventTypeDeadline:      {},
	EventTypeCustom:        {},
	EventTypeTask:          {},
}

func IsValidEventType(t string) bool {
	_, ok := validEventTypes[t]
	return ok
}

const (
	AttendeeRoleOwner  = "owner"
	AttendeeRoleEditor = "editor"
	AttendeeRoleViewer = "viewer"
)

var validInviteRoles = map[string]struct{}{
	AttendeeRoleEditor: {},
	AttendeeRoleViewer: {},
}

func IsValidInviteRole(role string) bool {
	_, ok := validInviteRoles[role]
	return ok
}

const (
	RSVPPending  = "pending"
	RSVPAccepted = "accepted"
	RSVPDeclined = "declined"
)

var validRSVPStatuses = map[string]struct{}{
	RSVPPending:  {},
	RSVPAccepted: {},
	RSVPDeclined: {},
}

func IsValidRSVPStatus(status string) bool {
	_, ok := validRSVPStatuses[status]
	return ok
}

const (
	VisibilityPrivate = "private"
	VisibilityShared  = "shared"
	VisibilityPublic  = "public"
)

var validVisibilities = map[string]struct{}{
	VisibilityPrivate: {},
	VisibilityShared:  {},
	VisibilityPublic:  {},
}

func IsValidVisibility(v string) bool {
	_, ok := validVisibilities[v]
	return ok
}

const (
	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

var validPriorities = map[string]struct{}{
	PriorityLow:    {},
	PriorityMedium: {},
	PriorityHigh:   {},
	PriorityUrgent: {},
}

func IsValidPriority(p string) bool {
	_, ok := validPriorities[p]
	return ok
}

const (
	EventStatusScheduled = "scheduled"
	EventStatusDone      = "done"
	EventStatusPassed    = "passed"
	EventStatusRejected  = "rejected"
	EventStatusOffer     = "offer"
	EventStatusCancelled = "cancelled"
)

var validEventStatuses = map[string]struct{}{
	EventStatusScheduled: {},
	EventStatusDone:      {},
	EventStatusPassed:    {},
	EventStatusRejected:  {},
	EventStatusOffer:     {},
	EventStatusCancelled: {},
}

func IsValidEventStatus(s string) bool {
	_, ok := validEventStatuses[s]
	return ok
}

const (
	KindInterview = "interview"
	KindDeadline  = "deadline"
	KindStudy     = "study"
	KindOther     = "other"
)

var validKinds = map[string]struct{}{
	KindInterview: {},
	KindDeadline:  {},
	KindStudy:     {},
	KindOther:     {},
}

func IsValidKind(k string) bool {
	_, ok := validKinds[k]
	return ok
}

const MaxLabelLen = 120

const (
	ScopeSingle = "single"
	ScopeSeries = "series"
)

func IsValidScope(scope string) bool {
	return scope == ScopeSingle || scope == ScopeSeries
}

type Event struct {
	ID                  string      `json:"id"`
	OrgID               string      `json:"org_id"`
	CreatedBy           string      `json:"created_by"`
	EventType           string      `json:"event_type"`
	Title               string      `json:"title"`
	Notes               *string     `json:"notes"`
	MeetingURL          *string     `json:"meeting_url"`
	StartsAt            time.Time   `json:"starts_at"`
	EndsAt              *time.Time  `json:"ends_at"`
	AllDay              bool        `json:"all_day"`
	Visibility          string      `json:"visibility"`
	GroupID             *string     `json:"group_id"`
	CourseID            *string     `json:"course_id"`
	EntityType          *string     `json:"entity_type"`
	EntityID            *string     `json:"entity_id"`
	RecurrenceRule      *string     `json:"recurrence_rule"`
	RecurrenceParentID  *string     `json:"recurrence_parent_id"`
	ExcludedOccurrences []time.Time `json:"-"`
	Status              string      `json:"status"`

	CompletedAt *time.Time `json:"completed_at"`

	Priority *string `json:"priority"`

	Kind      string    `json:"kind"`
	Company   *string   `json:"company"`
	Round     *string   `json:"round"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	IsVirtual bool `json:"is_virtual"`
}

type Attendee struct {
	EventID    string  `json:"event_id"`
	UserID     string  `json:"user_id"`
	Role       string  `json:"role"`
	RSVPStatus string  `json:"rsvp_status"`
	Name       *string `json:"name,omitempty"`
	Email      *string `json:"email,omitempty"`
}

type EventInvite struct {
	ID         string     `json:"id"`
	EventID    string     `json:"event_id"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	TokenHash  string     `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
