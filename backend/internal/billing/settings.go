package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/secrets"
)

const (
	SourceInstructor = "instructor"
	SourceAffiliate  = "affiliate"

	basisPoints = 10000

	commissionPercent = "percentage"
	commissionFixed   = "fixed"

	defaultShareBP      = 7000
	defaultHoldDays     = 14
	defaultReferralHold = 30
	defaultCookieDays   = 30
	defaultMinPayout    = 5000
	defaultCommission   = 1000
)

var (
	ErrNotFound       = errors.New("billing: not found")
	ErrAddressNeeded  = errors.New("billing: billing address needed")
	ErrBelowMinimum   = errors.New("billing: balance is below the minimum payout")
	ErrNoMethod       = errors.New("billing: no payout method")
	ErrSettled        = errors.New("billing: payout is already settled")
	ErrReferralsOff   = errors.New("billing: referrals are off")
	ErrGiftInvalid    = errors.New("billing: gift code is not valid")
	ErrGiftRedeemed   = errors.New("billing: gift was already used")
	ErrAlreadyOwned   = errors.New("billing: already enrolled")
	ErrSharesTooLarge = errors.New("billing: shares add up to more than 100%")
)

type FieldError map[string]string

func (FieldError) Error() string { return "billing: invalid input" }

type Seller struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	TaxID   string `json:"tax_id"`
}

type Settings struct {
	Seller Seller `json:"seller"`

	ShareEnabled   bool `json:"share_enabled"`
	ShareBP        int  `json:"share_bp"`
	HoldDays       int  `json:"hold_days"`
	MinPayoutCents int  `json:"min_payout_cents"`

	ReferralsEnabled bool   `json:"referrals_enabled"`
	CommissionType   string `json:"commission_type"`
	CommissionValue  int    `json:"commission_value"`
	CookieDays       int    `json:"cookie_days"`
	ReferralHoldDays int    `json:"referral_hold_days"`
}

func defaults() Settings {
	return Settings{
		ShareBP: defaultShareBP, HoldDays: defaultHoldDays, MinPayoutCents: defaultMinPayout,
		CommissionType: commissionPercent, CommissionValue: defaultCommission, CookieDays: defaultCookieDays, ReferralHoldDays: defaultReferralHold,
	}
}

func (s *Settings) validate() error {
	f := FieldError{}
	s.Seller.Name, s.Seller.Address, s.Seller.TaxID = strings.TrimSpace(s.Seller.Name), strings.TrimSpace(s.Seller.Address), strings.TrimSpace(s.Seller.TaxID)
	between := func(field string, v, lo, hi int) {
		if v < lo || v > hi {
			f[field] = fmt.Sprintf("Use a number from %d to %d.", lo, hi)
		}
	}
	between("share_bp", s.ShareBP, 0, basisPoints)
	between("hold_days", s.HoldDays, 0, 365)
	between("referral_hold_days", s.ReferralHoldDays, 0, 365)
	between("cookie_days", s.CookieDays, 1, 365)
	between("min_payout_cents", s.MinPayoutCents, 1, 100_000_000)
	switch s.CommissionType {
	case commissionPercent:
		between("commission_value", s.CommissionValue, 0, basisPoints)
	case commissionFixed:
		between("commission_value", s.CommissionValue, 0, 100_000_000)
	default:
		f["commission_type"] = "Choose a commission type."
	}
	if len(s.Seller.Name) > 200 || len(s.Seller.Address) > 500 || len(s.Seller.TaxID) > 40 {
		f["seller"] = "The seller details are too long."
	}
	if len(f) > 0 {
		return f
	}
	return nil
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func settings(ctx context.Context, db querier, orgID string) (Settings, error) {
	s := defaults()
	var raw json.RawMessage
	err := db.QueryRow(ctx, `SELECT revenue FROM org_settings WHERE org_id = $1`, orgID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("billing: settings: %w", err)
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return s, fmt.Errorf("billing: decode settings: %w", err)
	}
	return s, nil
}

type Service struct {
	pool        *pgxpool.Pool
	vault       *secrets.Vault
	currency    string
	frontendURL string
}

func NewService(pool *pgxpool.Pool, vault *secrets.Vault, currency, frontendURL string) *Service {
	return &Service{pool: pool, vault: vault, currency: currency, frontendURL: frontendURL}
}

func (s *Service) Settings(ctx context.Context, orgID string) (Settings, error) {
	return settings(ctx, s.pool, orgID)
}

func (s *Service) SaveSettings(ctx context.Context, orgID, actorID string, next Settings) (Settings, error) {
	if err := next.validate(); err != nil {
		return Settings{}, err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		before, err := settings(ctx, tx, orgID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO org_settings (org_id, revenue) VALUES ($1, $2)
			ON CONFLICT (org_id) DO UPDATE SET revenue = EXCLUDED.revenue, updated_at = now()`, orgID, next); err != nil {
			return fmt.Errorf("billing: save settings: %w", err)
		}
		return audit(ctx, tx, orgID, actorID, "billing.settings_updated", "organization", orgID, before, next)
	})
	return next, err
}

func audit(ctx context.Context, tx pgx.Tx, orgID, actorID, action, target, targetID string, before, after any) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state) VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7)`,
		orgID, actorID, action, target, targetID, before, after); err != nil {
		return fmt.Errorf("billing: audit: %w", err)
	}
	return nil
}
