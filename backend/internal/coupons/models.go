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

	ErrExhausted = errors.New("coupons: redemption limit reached")

	ErrAlreadyUsed = errors.New("coupons: already used by this user")
	ErrExpired     = errors.New("coupons: expired or not yet active")
)

type Coupon struct {
	ID               string
	OrgID            string
	Code             string
	Description      string
	DiscountType     string
	DiscountValue    int
	MaxDiscountCents *int

	CourseIDs      []string
	MaxRedemptions *int
	RedeemedCount  int
	StartsAt       *time.Time
	ExpiresAt      *time.Time
	IsActive       bool
	CreatedBy      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Preview struct {
	Code                string `json:"code"`
	DiscountCents       int    `json:"discount_cents"`
	FinalAmountCents    int    `json:"final_amount_cents"`
	OriginalAmountCents int    `json:"original_amount_cents"`
}
