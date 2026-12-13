package mcpconnect

import "time"

const (
	ScopeCoursesRead    = "courses:read"
	ScopeNotesWrite     = "notes:write"
	ScopeSignals        = "signals:write"
	ScopeCalendarManage = "calendar:manage"
	ScopeInterviewPrep  = "interview_prep:manage"
	ScopePaths          = "paths:manage"
	ScopeJournal        = "journal:manage"
	ScopeHabits         = "habits:manage"
	ScopeWikiRead       = "wiki:read"

	// ScopeMemory is for the personal notes server (Basic Memory), not for lms tools:
	// lms only issues it, and that server checks it through /oauth/verify.
	ScopeMemory = "memory:manage"
)

var AllScopes = []string{ScopeCoursesRead, ScopeNotesWrite, ScopeSignals, ScopeCalendarManage, ScopeInterviewPrep, ScopePaths, ScopeJournal, ScopeHabits, ScopeWikiRead}

// ExternalScopes are issued by lms for other resource servers; no lms tool accepts them,
// and lms's own protected-resource metadata does not offer them.
var ExternalScopes = []string{ScopeMemory}

var DefaultScopes = []string{ScopeCoursesRead}

var ScopeDescriptions = map[string]string{
	ScopeCoursesRead:    "Read your enrolled courses and lesson content",
	ScopeNotesWrite:     "Read and write your personal lesson notes",
	ScopeSignals:        "Log what you understood or struggled with",
	ScopeCalendarManage: "View, create, update, and delete events on your calendar",
	ScopeInterviewPrep:  "Create and run interview-prep practice plans, submit coding answers, and view your readiness report",
	ScopePaths:          "View and manage your problem-path trackers, items, and cross-path solve progress",
	ScopeJournal:        "View, add, edit, and delete entries in your personal learning journal",
	ScopeHabits:         "View, create, edit, and delete your habits, and check off completions",
	ScopeWikiRead:       "Read your org's wiki spaces and pages, and the links between them",
	ScopeMemory:         "Read and write your personal notes (Memory)",
}

var retiredScopes = []string{"system_design:manage", "wiki:write"}

func validScope(s string) bool {
	switch s {
	case ScopeCoursesRead, ScopeNotesWrite, ScopeSignals, ScopeCalendarManage, ScopeInterviewPrep, ScopePaths, ScopeJournal, ScopeHabits, ScopeWikiRead, ScopeMemory:
		return true
	default:
		return false
	}
}

type Client struct {
	ClientID     string    `json:"client_id"`
	ClientName   string    `json:"client_name"`
	RedirectURIs []string  `json:"redirect_uris"`
	CreatedAt    time.Time `json:"created_at"`
}

type Connection struct {
	ID         string     `json:"id"`
	OrgID      string     `json:"-"`
	UserID     string     `json:"-"`
	ClientID   string     `json:"client_id"`
	ClientName string     `json:"client_name"`
	Scopes     []string   `json:"scopes"`
	Status     string     `json:"status"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type AuthCode struct {
	Code          string
	ClientID      string
	OrgID         string
	UserID        string
	Scopes        []string
	CodeChallenge string
	RedirectURI   string
	ExpiresAt     time.Time
}

const authCodeTTL = 2 * time.Minute

const accessTokenTTL = time.Hour

const refreshTokenTTL = 720 * time.Hour
