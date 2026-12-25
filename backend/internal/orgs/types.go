package orgs

import (
	"time"

	"github.com/mindforge/backend/internal/middleware"
)

const (
	RoleOwner      = "owner"
	RoleAdmin      = "admin"
	RoleMentor     = "mentor"
	RoleInstructor = "instructor"
	RoleLearner    = "learner"
)

const (
	StatusPendingVerification = "pending_verification"
	StatusOnboarding          = "onboarding"
	StatusActive              = "active"
	StatusSuspended           = "suspended"
	StatusArchived            = "archived"
)

const (
	MemberActive    = "active"
	MemberSuspended = "suspended"
	MemberRemoved   = "removed"
)

const (
	OrgTypeSchool     = "school"
	OrgTypeCollege    = "college"
	OrgTypeUniversity = "university"
	OrgTypeBootcamp   = "bootcamp"
	OrgTypeCorporate  = "corporate"
	OrgTypeTutor      = "tutor"
)

var validOrgTypes = map[string]struct{}{
	OrgTypeSchool: {}, OrgTypeCollege: {}, OrgTypeUniversity: {},
	OrgTypeBootcamp: {}, OrgTypeCorporate: {}, OrgTypeTutor: {},
}

func IsValidOrgType(t string) bool {
	_, ok := validOrgTypes[t]
	return ok
}

func CanGrantRole(actorRole, granteeRole string) bool {
	if actorRole == RoleOwner {
		return true
	}
	return middleware.OrgRoleRank[actorRole] > middleware.OrgRoleRank[granteeRole]
}

var reservedSlugs = map[string]struct{}{
	"api": {}, "admin": {}, "app": {}, "www": {}, "auth": {},
	"static": {}, "assets": {}, "login": {}, "signup": {}, "billing": {},
	"support": {}, "status": {}, "docs": {}, "help": {},
}

func IsReservedSlug(slug string) bool {
	_, ok := reservedSlugs[slug]
	return ok
}

var publicEmailDomains = map[string]struct{}{
	"gmail.com": {}, "outlook.com": {}, "yahoo.com": {}, "hotmail.com": {},
	"icloud.com": {}, "protonmail.com": {}, "live.com": {}, "msn.com": {},
}

func IsPublicEmailDomain(domain string) bool {
	_, ok := publicEmailDomains[domain]
	return ok
}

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
	Title     *string   `json:"title"`
}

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

	EmailStatus string  `json:"email_status"`
	EmailError  *string `json:"email_error,omitempty"`

	InactiveProjects []string `json:"inactive_projects,omitempty"`
}

type InvitePage struct {
	Invites    []Invite `json:"invites"`
	NextCursor string   `json:"next_cursor,omitempty"`
	Total      int      `json:"total"`
}

type BatchCreateResult struct {
	Queued   int             `json:"queued"`
	JobCount int             `json:"job_count"`
	Skipped  []SkippedInvite `json:"skipped"`
}

type SkippedInvite struct {
	Email  string `json:"email"`
	Reason string `json:"reason"`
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
	Title  *string `json:"title"`
}

type AddDomainRequest struct {
	Domain             string `json:"domain"`
	VerificationMethod string `json:"verification_method"`
}

type VerifyDomainRequest struct {
	DomainID string `json:"domain_id"`
}

type SaveOnboardingRequest struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	LogoURL     *string `json:"logo_url"`
	OrgType     *string `json:"org_type"`

	AllowedDomains *[]string `json:"allowed_domains"`
	SSOEnabled     *bool     `json:"sso_enabled"`
	SSOProvider    *string   `json:"sso_provider"`

	SeatLimit *int `json:"seat_limit"`
}
