package authz

import (
	"encoding/json"
	"time"
)

type Permission struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Module      string    `json:"module"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Role struct {
	ID          string    `json:"id"`
	OrgID       *string   `json:"org_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	IsEditable  bool      `json:"is_editable"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AuditEntry struct {
	ID         int64           `json:"id"`
	OrgID      *string         `json:"org_id"`
	OrgName    *string         `json:"org_name"`
	ActorID    *string         `json:"actor_id"`
	ActorName  *string         `json:"actor_name"`
	ActorEmail *string         `json:"actor_email"`
	Action     string          `json:"action"`
	EntityType *string         `json:"entity_type"`
	EntityID   string          `json:"entity_id"`
	Diff       json.RawMessage `json:"diff"`

	IPAddress *string   `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRoleAssignment struct {
	UserID string `json:"user_id"`
	OrgID  string `json:"org_id"`
}

type AuditDiff struct {
	Before any `json:"before,omitempty"`
	After  any `json:"after,omitempty"`
}

type CreateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateRoleRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type SetPermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids"`
}

type AssignRoleRequest struct {
	RoleID string `json:"role_id"`
}

type GrantPermissionRequest struct {
	PermissionID string `json:"permission_id"`
}

type SetUserStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type ListPermissionsParams struct {
	Module string
	Active *bool
	Limit  int
	Offset int
}

type ListRolesParams struct {
	OrgID         string
	IncludeSystem bool
	Search        string
	ActiveOnly    bool
	Limit         int
	Offset        int
}

type ListUsersParams struct {
	OrgID  string
	Search string
	Status string
	Role   string
	Sort   string
	Desc   bool
	Limit  int
	Offset int
}

type UserSummary struct {
	ID        string   `json:"id"`
	MemberID  string   `json:"member_id"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	AvatarURL *string  `json:"avatar_url"`
	OrgRole   string   `json:"org_role"`
	RoleNames []string `json:"role_names"`

	Status        string    `json:"status"`
	AccountStatus string    `json:"account_status"`
	JoinedAt      time.Time `json:"joined_at"`

	Manageable bool `json:"manageable"`

	Title *string `json:"title"`

	GrantableOrgRoles []string `json:"grantable_org_roles,omitempty"`
}

type SecurityEvent struct {
	Event     string    `json:"event"`
	IP        *string   `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type ListAuditParams struct {
	OrgID      string
	EntityType string
	EntityID   string

	SubjectID string
	Action    string
	ActorID   string
	Limit     int
	Offset    int
}

type MyRole struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}
