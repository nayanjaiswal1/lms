// Package groups owns the group tree: identity, hierarchy and membership.
// Every other capability (courses, chat, sessions, calendar, projects) is a
// module that points at group_id and asks this package who may touch it.
package groups

import (
	"errors"
	"time"
)

// PermManage is the permission that makes a caller a group manager: it lifts
// mentor scoping across the whole org.
const PermManage = "groups.manage"

// Member roles stored in group_members.role.
const (
	RoleStudent = "student"
	RoleMentor  = "mentor"
)

// Group statuses.
const (
	StatusActive   = "active"
	StatusArchived = "archived"
)

// AssigneeGroup is content_assignments.assignee_type (and assessments.parent_type)
// for content assigned to a group; it covers the group's whole subtree.
const AssigneeGroup = "group"

// Level is how much a caller may do on one group. Higher levels include the
// lower ones.
type Level int

const (
	LevelNone Level = iota
	LevelMember
	LevelMentor
	LevelManager
)

// String is the wire form used in the API ("access" on a group).
func (l Level) String() string {
	switch l {
	case LevelManager:
		return "manager"
	case LevelMentor:
		return "mentor"
	case LevelMember:
		return "member"
	default:
		return "none"
	}
}

var (
	ErrNotFound      = errors.New("groups: not found")
	ErrInvalidParent = errors.New("groups: parent group not found in this organization")
	ErrCyclicParent  = errors.New("groups: cannot move a group under its own descendant")
	ErrForbidden     = errors.New("groups: insufficient access to this group")
)

// Group is one node of the tree, with the counts the list and hub pages show.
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
	// Access is the caller's level on this group; "none" marks an ancestor
	// shown only so a mentor's groups keep their breadcrumb.
	Access string `json:"access"`
}

// Member is one participant of a group.
type Member struct {
	UserID  string    `json:"user_id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Role    string    `json:"role"`
	IsLead  bool      `json:"is_lead"`
	AddedAt time.Time `json:"added_at"`
}
