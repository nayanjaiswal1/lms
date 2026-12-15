package coupons

import (
	"errors"
	"time"
)

const (
	DiscountTypePercent = "percent"
	DiscountTypeFixed   = "fixed"
)

const PermissionManageCoupons = "payments.manage_coupons"

var (
	ErrNotFound = errors.New("coupons: not found")
	ErrInvalid  = errors.New("coupons: invalid input")

	ErrNotStarted   = errors.New("coupons: not active yet")
	ErrExpired      = errors.New("coupons: expired")
	ErrInactive     = errors.New("coupons: deactivated")
	ErrExhausted    = errors.New("coupons: redemption limit reached")
	ErrUserLimit    = errors.New("coupons: per-user limit reached")
	ErrBelowMinimum = errors.New("coupons: purchase below the coupon minimum")
)

type Coupon struct {
	ID               string
	OrgID            string
	Code             string
	Description      string
	DiscountType     string
	DiscountValue    int
	MaxDiscountCents *int

	CourseIDs        []string
	MaxRedemptions   *int
	RedeemedCount    int
	MinPurchaseCents int
	MaxPerUser       int
	StartsAt         *time.Time
	ExpiresAt        *time.Time
	IsActive         bool
	CreatedBy        *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CouponUpdate struct {
	Description      string
	IsActive         bool
	ExpiresAt        *time.Time
	MaxRedemptions   *int
	MaxDiscountCents *int
	MinPurchaseCents int
	MaxPerUser       int
	CourseIDs        []string
}

func checkUsable(c Coupon, now time.Time, amountCents int) error {
	switch {
	case c.StartsAt != nil && now.Before(*c.StartsAt):
		return ErrNotStarted
	case c.ExpiresAt != nil && now.After(*c.ExpiresAt):
		return ErrExpired
	case c.MaxRedemptions != nil && c.RedeemedCount >= *c.MaxRedemptions:
		return ErrExhausted
	case amountCents < c.MinPurchaseCents:
		return ErrBelowMinimum
	}
	return nil
}

type Preview struct {
	Code                string `json:"code"`
	DiscountCents       int    `json:"discount_cents"`
	FinalAmountCents    int    `json:"final_amount_cents"`
	OriginalAmountCents int    `json:"original_amount_cents"`
	RegionalPriceWins   bool   `json:"regional_price_wins,omitempty"`
}
