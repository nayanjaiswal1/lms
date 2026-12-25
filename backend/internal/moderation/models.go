package moderation

import "time"

const (
	ContentWikiPage     = "wiki_page"
	ContentCourseModule = "course_module"
	ContentGroupMessage = "group_message"
	ContentThread       = "discussion_thread"
	ContentReply        = "discussion_reply"
)

var validContentTypes = map[string]struct{}{
	ContentWikiPage:     {},
	ContentCourseModule: {},
	ContentGroupMessage: {},
	ContentThread:       {},
	ContentReply:        {},
}

func IsValidContentType(contentType string) bool {
	_, ok := validContentTypes[contentType]
	return ok
}

const (
	ReasonIllegal    = "illegal"
	ReasonCopyright  = "copyright"
	ReasonSpam       = "spam"
	ReasonHarassment = "harassment"
	ReasonOther      = "other"
)

var validReasons = map[string]struct{}{
	ReasonIllegal:    {},
	ReasonCopyright:  {},
	ReasonSpam:       {},
	ReasonHarassment: {},
	ReasonOther:      {},
}

func IsValidReason(reason string) bool {
	_, ok := validReasons[reason]
	return ok
}

const (
	StatusPending   = "pending"
	StatusReviewing = "reviewing"
	StatusRemoved   = "removed"
	StatusDismissed = "dismissed"
)

var validStatuses = map[string]struct{}{
	StatusPending:   {},
	StatusReviewing: {},
	StatusRemoved:   {},
	StatusDismissed: {},
}

func IsValidStatus(status string) bool {
	_, ok := validStatuses[status]
	return ok
}

type Report struct {
	ID             string    `json:"id"`
	OrgID          string    `json:"org_id"`
	ReporterID     string    `json:"reporter_id"`
	ContentType    string    `json:"content_type"`
	ContentID      string    `json:"content_id"`
	Reason         string    `json:"reason"`
	Description    *string   `json:"description"`
	Status         string    `json:"status"`
	ResolvedBy     *string   `json:"resolved_by"`
	ResolutionNote *string   `json:"resolution_note"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
