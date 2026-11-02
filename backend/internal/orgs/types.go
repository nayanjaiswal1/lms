package orgs

import (
	"time"

	"github.com/mindforge/backend/internal/middleware"
)

// Role constants
const (
	RoleOwner      = "owner"
	RoleAdmin      = "admin"
	RoleMentor     = "mentor"
	RoleInstructor = "instructor"
	RoleLearner    = "learner"
)

// Org status constants
const (
	StatusPendingVerification = "pending_verification"
	StatusOnboarding          = "onboarding"
	StatusActive              = "active"
	StatusSuspended           = "suspended"
	StatusArchived            = "archived"
)

// Member status constants
const (
	MemberActive    = "active"
	MemberSuspended = "suspended"
	MemberRemoved   = "removed"
)

// Org type constants — drive the frontend terminology map (Teacher vs
// Mentor, Class vs Batch, etc). A nil OrgType keeps the app's generic wording.
const (
	OrgTypeSchool     = "school"
	OrgTypeCollege    = "college"
	OrgTypeUniversity = "university"
	OrgTypeBootcamp   = "bootcamp"
	OrgTypeCorporate  = "corporate"
)

var validOrgTypes = map[string]struct{}{
	OrgTypeSchool: {}, OrgTypeCollege: {}, OrgTypeUniversity: {},
	OrgTypeBootcamp: {}, OrgTypeCorporate: {},
}

func IsValidOrgType(t string) bool {
	_, ok := validOrgTypes[t]
	return ok
}

// CanGrantRole returns true if actorRole can assign granteeRole.
// Owner can assign any role. Others can only assign roles strictly below their own.
func CanGrantRole(actorRole, granteeRole string) bool {
	if actorRole == RoleOwner {
		return true
	}
	return middleware.OrgRoleRank[actorRole] > middleware.OrgRoleRank[granteeRole]
}

// reservedSlugs is enforced at application layer before DB insert.
var reservedSlugs = map[string]struct{}{
	"api": {}, "admin": {}, "app": {}, "www": {}, "auth": {},
	"static": {}, "assets": {}, "login": {}, "signup": {}, "billing": {},
	"support": {}, "status": {}, "docs": {}, "help": {},
}

func IsReservedSlug(slug string) bool {
	_, ok := reservedSlugs[slug]
	return ok
}

// publicEmailDomains is a blocklist for org domain verification.
var publicEmailDomains = map[string]struct{}{
	"gmail.com": {}, "outlook.com": {}, "yahoo.com": {}, "hotmail.com": {},
	"icloud.com": {}, "protonmail.com": {}, "live.com": {}, "msn.com": {},
}

func IsPublicEmailDomain(domain string) bool {
	_, ok := publicEmailDomains[domain]
	return ok
}

// Domain types

type Org struct {
	ID                    string     `json:"id"`
	Slug                  string     `json:"slug"`
	Name                  string     `json:"name"`
	LogoURL               *string    `json:"logo_url"`
	Description           *string    `json:"description"`
	OrgType               *string    `json:"org_type"`
	Status                string     `json:"status"`
	SeatLimit             *int       `json:"seat_limit"`
	ActiveMemberCount     int        `json:"active_member_count"`
	OnboardingStep        int        `json:"onboarding_step"`
	OnboardingCompletedAt *time.Time `json:"onboarding_completed_at"`
	ActivatedAt           *time.Time `json:"activated_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

type OrgSummary struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// AdminOrgSummary is one row of the platform admin's cross-tenant org
// picker (GET /api/admin/orgs) — no membership role, since the caller isn't
// necessarily a member of the org they're looking up.
type AdminOrgSummary struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Status string `json:"status"`
	TierID string `json:"tier_id"`
}

type Member struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AvatarURL *string   `json:"avatar_url"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	JoinedAt  time.Time `json:"joined_at"`
}

// MemberBrief is the directory view of a member for view_members-only callers:
// no email, status or join date.
type MemberBrief struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
	Role      string  `json:"role"`
}

type MemberBriefPage struct {
	Members    []MemberBrief `json:"members"`
	NextCursor string        `json:"next_cursor,omitempty"`
}

// directory strips a full page down to the fields a view_members caller may see.
func (p *MemberPage) directory() MemberBriefPage {
	out := MemberBriefPage{Members: make([]MemberBrief, 0, len(p.Members)), NextCursor: p.NextCursor}
	for _, m := range p.Members {
		out.Members = append(out.Members, MemberBrief{ID: m.ID, UserID: m.UserID, Name: m.Name, AvatarURL: m.AvatarURL, Role: m.Role})
	}
	return out
}

type MemberPage struct {
	Members    []Member `json:"members"`
	NextCursor string   `json:"next_cursor,omitempty"`
}

type Invite struct {
	ID          string     `json:"id"`
	OrgID       string     `json:"org_id"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	InvitedByID string     `json:"invited_by"`
	ExpiresAt   time.Time  `json:"expires_at"`
	AcceptedAt  *time.Time `json:"accepted_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
	// EmailStatus is the delivery result of the invite email: pending|sent|failed.
	EmailStatus string  `json:"email_status"`
	EmailError  *string `json:"email_error,omitempty"`
	// InactiveProjects lists project workspaces this invite was issued for
	// that were no longer recruiting/active at Join time: the user joined the
	// org but not those projects. Set only by Join.
	InactiveProjects []string `json:"inactive_projects,omitempty"`
}

type InvitePage struct {
	Invites    []Invite `json:"invites"`
	NextCursor string   `json:"next_cursor,omitempty"`
	Total      int      `json:"total"`
}

// BatchCreateResult is returned by POST /api/orgs/{id}/invites/batch.
type BatchCreateResult struct {
	Queued   int             `json:"queued"`
	JobCount int             `json:"job_count"`
	Skipped  []SkippedInvite `json:"skipped"`
}

type SkippedInvite struct {
	Email  string `json:"email"`
	Reason string `json:"reason"` // "invalid_email" | "duplicate" | "already_member"
}

type BatchResendItem struct {
	InviteID string `json:"invite_id"`
	Email    string `json:"email"`
	Token    string `json:"token"`
}

type Domain struct {
	ID                 string     `json:"id"`
	OrgID              string     `json:"org_id"`
	Domain             string     `json:"domain"`
	Verified           bool       `json:"verified"`
	VerificationMethod *string    `json:"verification_method"`
	VerificationToken  string     `json:"verification_token"`
	VerifiedAt         *time.Time `json:"verified_at"`
	AutoJoinEnabled    bool       `json:"auto_join_enabled"`
	CreatedAt          time.Time  `json:"created_at"`
}

type OrgAuthConfig struct {
	OrgID          string   `json:"org_id"`
	SSOEnabled     bool     `json:"sso_enabled"`
	SSOProvider    *string  `json:"sso_provider"`
	PasswordPolicy any      `json:"password_policy"`
	AllowedDomains []string `json:"allowed_domains"`
}

type OnboardingState struct {
	Step                  int            `json:"step"`
	OnboardingCompletedAt *time.Time     `json:"onboarding_completed_at"`
	Org                   *Org           `json:"org"`
	AuthConfig            *OrgAuthConfig `json:"auth_config"`
}

// Request types

type CreateOrgRequest struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	LogoURL     *string `json:"logo_url"`
}

type UpdateOrgRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	LogoURL     *string `json:"logo_url"`
	OrgType     *string `json:"org_type"`
	SeatLimit   *int    `json:"seat_limit"`
}

type CreateInviteRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type JoinOrgRequest struct {
	Token string `json:"token"`
}

type UpdateMemberRequest struct {
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

type AddDomainRequest struct {
	Domain             string `json:"domain"`
	VerificationMethod string `json:"verification_method"`
}

type VerifyDomainRequest struct {
	DomainID string `json:"domain_id"`
}

type SaveOnboardingRequest struct {
	// Step 1 — Identity
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	LogoURL     *string `json:"logo_url"`
	OrgType     *string `json:"org_type"`
	// Step 2 — Auth config
	AllowedDomains *[]string `json:"allowed_domains"`
	SSOEnabled     *bool     `json:"sso_enabled"`
	SSOProvider    *string   `json:"sso_provider"`
	// Step 3 — Plan
	SeatLimit *int `json:"seat_limit"`
	// Step 4 — Invites (handled via POST /invites, not stored here)
}
