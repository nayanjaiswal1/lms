package authz

import (
	"encoding/json"
	"time"
)

// Permission is a fine-grained capability code stored in the permissions table.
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

// Role is a named set of permissions. org_id NULL means a system-wide role.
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

// AuditEntry is a single row from the audit_logs table.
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
	// IPAddress is the client IP recorded by writers that capture it
	// (the orgs domain's audit writer); nil for RBAC-admin writes, which do not.
	IPAddress *string   `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

// UserRoleAssignment is a row from user_roles, scoped to an org.
type UserRoleAssignment struct {
	UserID string `json:"user_id"`
	OrgID  string `json:"org_id"`
}

// AuditDiff captures the before/after state, stored as audit_logs.before_state/after_state.
type AuditDiff struct {
	Before any `json:"before,omitempty"`
	After  any `json:"after,omitempty"`
}

// CreateRoleRequest is the body for POST /roles.
type CreateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateRoleRequest is the body for PATCH /roles/{id}.
type UpdateRoleRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// SetPermissionsRequest replaces all permissions on a role.
type SetPermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids"`
}

// AssignRoleRequest assigns a role to a user within the caller's tenant.
type AssignRoleRequest struct {
	RoleID string `json:"role_id"`
}

// GrantPermissionRequest grants a permission directly to a user, bypassing roles.
type GrantPermissionRequest struct {
	PermissionID string `json:"permission_id"`
}

// SetUserStatusRequest locks or restores a platform account.
// Status is one of "active", "suspended", "deactivated" (users.status).
type SetUserStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// ListPermissionsParams filters the permissions list.
type ListPermissionsParams struct {
	Module string
	Active *bool
	Limit  int
	Offset int
}

// ListRolesParams filters the roles list.
type ListRolesParams struct {
	OrgID         string
	IncludeSystem bool
	Search        string
	ActiveOnly    bool
	Limit         int
	Offset        int
}

// ListUsersParams filters the org's user list.
type ListUsersParams struct {
	OrgID  string
	Search string
	Limit  int
	Offset int
}

// UserSummary is a row in the tenant's user list, joined from org_members +
// users, with the names of RBAC roles currently assigned within the tenant.
// MemberID is the org_members.id primary key — required for lifecycle
// actions (suspend/activate/remove) which operate on the membership row,
// not the user row.
type UserSummary struct {
	ID        string   `json:"id"`
	MemberID  string   `json:"member_id"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	AvatarURL *string  `json:"avatar_url"`
	OrgRole   string   `json:"org_role"`
	RoleNames []string `json:"role_names"`
	// Status is the caller's org-membership status (org_members.status) — scoped
	// to this organization. AccountStatus is the platform account status
	// (users.status), which governs whether they can sign in at all. The two are
	// independent: an active member of this org may still hold a locked account.
	Status        string    `json:"status"`
	AccountStatus string    `json:"account_status"`
	JoinedAt      time.Time `json:"joined_at"`
	// Manageable is set per request for the caller: true when they outrank this
	// member (never themselves), so the UI offers only actions that will pass.
	Manageable bool `json:"manageable"`
	// GrantableOrgRoles is filled by the single-user endpoint only; the list
	// endpoint returns it once at the top level.
	GrantableOrgRoles []string `json:"grantable_org_roles,omitempty"`
}

// SecurityEvent is one row of the append-only auth_events trail (login,
// failed login, password/MFA/passkey changes, session revocation, ...).
type SecurityEvent struct {
	Event     string    `json:"event"`
	IP        *string   `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

// ListAuditParams filters the audit_logs list.
type ListAuditParams struct {
	OrgID      string
	EntityType string
	EntityID   string
	// SubjectID is a user id: matches entries done to the user (as target or via
	// their org membership row) and entries done by them (as actor).
	SubjectID string
	Limit     int
	Offset    int
}
