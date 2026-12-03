// Package entitlements links pricing_tiers (migration 004, marketing-only)
// to real enforcement: which tier an account is on, and what that tier
// allows. See docs/entitlements.md for the full design and what's
// deliberately not built yet.
package entitlements

import (
	"errors"
	"time"

	"github.com/mindforge/backend/internal/auth"
)

type Kind string

const (
	KindGate      Kind = "gate"
	KindQuota     Kind = "quota"
	KindUnlimited Kind = "unlimited"
)

const (
	PeriodDay        = "day"
	PeriodMonth      = "month"
	PeriodConcurrent = "concurrent"
	// PeriodTotal is a running total that never resets (stored bytes).
	PeriodTotal = "total"
)

// StorageQuotaKey is the org-tier byte limit on course files; usage_counters
// holds the bytes in use under the same key.
const StorageQuotaKey = "storage_bytes"

// OrgGateKeys and IndividualGateKeys are the fixed, known feature_key
// allowlists for kind=gate plan_limits rows — one key per axis (org tier vs
// individual tier), matching which resolver actually reads it
// (features.Service.Resolve, see its DefaultOrgID branch). Admin writes
// reject any feature_key outside these lists: a row nothing reads is dead
// config, not a feature.
var (
	OrgGateKeys = []string{"assessments", "gitlab_integration"}

	// what_now/revision_digest are deliberately excluded: they're per-user
	// opt-in beta grants (features.Service's GrantedFeatureKeys mechanism),
	// "no unlock path to advertise" per frontend/lib/features.ts's
	// REVISION_DIGEST comment — tier-gating them would contradict that.
	IndividualGateKeys = []string{
		"system_design", "interview_board", "load_test", "certificates",
	}

	// QuotaKeys are individual-tier only. Readers: labs.Service for the lab
	// keys (StartSession pre-check, RecordSessionContainerUsage accrual) and
	// auth's createSessionFamily for the sign-in session limit.
	QuotaKeys = []string{"lab_sessions_concurrent", "lab_hours", auth.LoginSessionsQuotaKey}

	// OrgQuotaKeys are the org-tier quota keys; orgstorage enforces storage_bytes.
	OrgQuotaKeys = []string{StorageQuotaKey}
)

var (
	ErrUnknownFeatureKey = errors.New("entitlements: unknown feature key")
	ErrInvalidTier       = errors.New("entitlements: tier does not exist or wrong audience")
	ErrQuotaExceeded     = errors.New("entitlements: quota exceeded")
	ErrSearchTooShort    = errors.New("entitlements: search query too short")
	ErrUnknownAccount    = errors.New("entitlements: unknown account")
	ErrReasonTooLong     = errors.New("entitlements: reason too long")
	ErrInvalidAccountIDs = errors.New("entitlements: invalid account ids")
	ErrInvalidLimit      = errors.New("entitlements: invalid limit value")
)

const (
	minUserSearchLen = 2
	userSearchLimit  = 50

	// MaxBulkTierAccounts caps one bulk tier change.
	MaxBulkTierAccounts = 200
	maxTierReasonLen    = 500
	tierHistoryLimit    = 20

	accountKindUser = "user"
	accountKindOrg  = "org"

	actionSessionLimitChanged = "user_session_limit_changed"
	actionUserTierChanged     = "user_tier_changed"
	actionOrgTierChanged      = "org_tier_changed"
	actionPlanLimitSet        = "plan_limit_set"
)

// TierChange is one audit row of an account's tier history.
type TierChange struct {
	OldTierID     string    `json:"old_tier_id"`
	NewTierID     string    `json:"new_tier_id"`
	OldTierName   string    `json:"old_tier_name"`
	NewTierName   string    `json:"new_tier_name"`
	Reason        string    `json:"reason"`
	ChangedByName string    `json:"changed_by_name"`
	ChangedAt     time.Time `json:"changed_at"`
}

// AccountUser is one row of the platform admin's user search: enough to pick
// a student and see which individual tier they are on.
type AccountUser struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	TierID   string `json:"tier_id"`
	TierName string `json:"tier_name"`
	// SessionLimitOverride is nil when the user follows their plan's limit.
	SessionLimitOverride *int `json:"session_limit_override"`
}

// PlanLimit is one (tier, feature_key) row — the admin-editable unit.
type PlanLimit struct {
	TierID       string    `json:"tier_id"`
	FeatureKey   string    `json:"feature_key"`
	Kind         Kind      `json:"kind"`
	BoolValue    *bool     `json:"bool_value,omitempty"`
	NumericValue *int      `json:"numeric_value,omitempty"`
	Period       *string   `json:"period,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UnlockInfo mirrors frontend/lib/features.ts's LockedFeatureInfo shape
// (UnlockVia/CTALabel/Reason) without importing the features package — see
// features.Service.Resolve, which converts this 1:1 into its own
// LockedFeatureInfo to avoid an entitlements<->features import cycle.
type UnlockInfo struct {
	UnlockVia string
	CTALabel  string
	Reason    string
}

// UsageStatus is one quota key's current standing for an account, for the
// "My Plan" usage bars (GET /api/me/usage).
type UsageStatus struct {
	FeatureKey string `json:"feature_key"`
	Used       int    `json:"used"`
	Limit      int    `json:"limit"`
	Period     string `json:"period"`
}
