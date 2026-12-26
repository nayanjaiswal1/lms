package groups

import (
	"errors"
	"time"
)

const PermManage = "groups.manage"

const (
	RoleStudent = "student"
	RoleMentor  = "mentor"
)

const (
	StatusActive   = "active"
	StatusArchived = "archived"
)

const AssigneeGroup = "group"

type Level int

const (
	LevelNone Level = iota
	LevelMember
	LevelMentor
	LevelHead
	LevelManager
)

func (l Level) String() string {
	switch l {
	case LevelManager:
		return "manager"
	case LevelHead:
		return "head"
	case LevelMentor:
		return "mentor"
	case LevelMember:
		return "member"
	default:
		return "none"
	}
}

var (
	ErrNotFound       = errors.New("groups: not found")
	ErrParentArchived = errors.New("groups: parent group is archived")
	ErrInvalidParent  = errors.New("groups: parent group not found in this organization")
	ErrCyclicParent   = errors.New("groups: cannot move a group under its own descendant")
	ErrForbidden      = errors.New("groups: insufficient access to this group")
	ErrGroupFull      = errors.New("groups: every student seat is taken")
	ErrLeadProtected  = errors.New("groups: only a manager can change or remove a group lead")
)

type Group struct {
	ID              string     `json:"id"`
	OrgID           string     `json:"org_id"`
	ParentID        *string    `json:"parent_id"`
	ParentName      *string    `json:"parent_name,omitempty"`
	Name            string     `json:"name"`
	Slug            string     `json:"slug"`
	Description     *string    `json:"description"`
	LevelLabel      *string    `json:"level_label"`
	ImageURL        *string    `json:"image_url"`
	StartsAt        *time.Time `json:"starts_at"`
	EndsAt          *time.Time `json:"ends_at"`
	Status          string     `json:"status"`
	CreatedBy       string     `json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	LeadMentorID    *string    `json:"lead_mentor_id"`
	MemberCount     int        `json:"member_count"`
	MentorCount     int        `json:"mentor_count"`
	ChildCount      int        `json:"child_count"`
	UnresolvedCount int        `json:"unresolved_count"`
	MaxMembers      *int       `json:"max_members"`
	WaitlistCount   int        `json:"waitlist_count"`

	Access string `json:"access"`
}

type Member struct {
	UserID  string    `json:"user_id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Role    string    `json:"role"`
	IsLead  bool      `json:"is_lead"`
	AddedAt time.Time `json:"added_at"`
}
