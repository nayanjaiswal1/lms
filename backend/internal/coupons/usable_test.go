package coupons

import (
	"errors"
	"testing"
	"time"
)

func TestCheckUsableReturnsDistinctReasons(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	later, earlier := now.Add(time.Hour), now.Add(-time.Hour)
	one := 1
	cases := []struct {
		name   string
		c      Coupon
		amount int
		want   error
	}{
		{"usable", Coupon{MinPurchaseCents: 500}, 500, nil},
		{"not started", Coupon{StartsAt: &later}, 1000, ErrNotStarted},
		{"expired", Coupon{ExpiresAt: &earlier}, 1000, ErrExpired},
		{"exhausted", Coupon{MaxRedemptions: &one, RedeemedCount: 1}, 1000, ErrExhausted},
		{"below minimum", Coupon{MinPurchaseCents: 500}, 499, ErrBelowMinimum},
	}
	for _, tc := range cases {
		if got := checkUsable(tc.c, now, tc.amount); !errors.Is(got, tc.want) {
			t.Errorf("%s: want %v, got %v", tc.name, tc.want, got)
		}
	}
}
