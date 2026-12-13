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

	PeriodTotal = "total"
)

const StorageQuotaKey = "storage_bytes"

var (
	OrgGateKeys = []string{"assessments", "gitlab_integration"}

	IndividualGateKeys = []string{
		"system_design", "interview_board", "load_test", "certificates",
	}

	QuotaKeys = []string{"lab_sessions_concurrent", "lab_hours", auth.LoginSessionsQuotaKey}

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

type TierChange struct {
	OldTierID     string    `json:"old_tier_id"`
	NewTierID     string    `json:"new_tier_id"`
	OldTierName   string    `json:"old_tier_name"`
	NewTierName   string    `json:"new_tier_name"`
	Reason        string    `json:"reason"`
	ChangedByName string    `json:"changed_by_name"`
	ChangedAt     time.Time `json:"changed_at"`
}

type AccountUser struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	TierID   string `json:"tier_id"`
	TierName string `json:"tier_name"`

	SessionLimitOverride *int `json:"session_limit_override"`
}

type PlanLimit struct {
	TierID       string    `json:"tier_id"`
	FeatureKey   string    `json:"feature_key"`
	Kind         Kind      `json:"kind"`
	BoolValue    *bool     `json:"bool_value,omitempty"`
	NumericValue *int      `json:"numeric_value,omitempty"`
	Period       *string   `json:"period,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UnlockInfo struct {
	UnlockVia string
	CTALabel  string
	Reason    string
}

type UnlockingTier struct {
	Name   string
	OnSale bool
}

type UsageStatus struct {
	FeatureKey string `json:"feature_key"`
	Used       int    `json:"used"`
	Limit      int    `json:"limit"`
	Period     string `json:"period"`
}
