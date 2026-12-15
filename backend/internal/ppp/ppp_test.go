package ppp

import (
	"errors"
	"testing"
)

func TestDiscountPct(t *testing.T) {
	for _, tc := range []struct {
		name   string
		factor float64
		want   int
	}{
		{"full-price country is never discounted (clamp regression)", 1.0, 0},
		{"unknown country has factor 1", 1.0, 0},
		{"India 0.30 gives 70% off", 0.30, 70},
		{"Ethiopia 0.15 is capped at the max", 0.15, 70},
		{"Canada 5% is below the minimum, dropped", 0.95, 0},
		{"exactly the minimum is kept", 0.90, 10},
		{"bad factor gives nothing", 0, 0},
	} {
		if got := DiscountPct(tc.factor, DefaultMinDiscount, DefaultMaxDiscount); got != tc.want {
			t.Errorf("%s: DiscountPct(%v) = %d, want %d", tc.name, tc.factor, got, tc.want)
		}
	}
	if got := Apply(999, 70); got != 300 {
		t.Errorf("Apply(999, 70) = %d, want 300 (rounded)", got)
	}
	if got := Apply(1000, 0); got != 1000 {
		t.Errorf("no discount must keep the price, got %d", got)
	}
}

func TestBestNeverStacks(t *testing.T) {
	q := Quote{Country: "IN", Percent: 70, OriginalCents: 1000, AmountCents: 300}
	if p := Best(1000, q, 200); p.DiscountType != DiscountTypePPP || p.AmountCents != 300 || p.PPPPercent != 70 {
		t.Fatalf("larger regional discount must win alone: %+v", p)
	}
	if p := Best(1000, q, 800); p.DiscountType != DiscountTypeCoupon || p.AmountCents != 200 || p.PPPPercent != 0 {
		t.Fatalf("larger coupon must win alone: %+v", p)
	}
	if p := Best(1000, Quote{AmountCents: 1000}, 0); p.DiscountType != "" || p.AmountCents != 1000 {
		t.Fatalf("no discount: %+v", p)
	}
}

func TestNormalize(t *testing.T) {
	if _, err := Normalize(Settings{MinDiscountPct: 50, MaxDiscountPct: 40}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("min above max must fail, got %v", err)
	}
	if _, err := Normalize(Settings{MaxDiscountPct: 95}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("max above %d must fail, got %v", MaxAllowedDiscount, err)
	}
	if _, err := Normalize(Settings{MaxDiscountPct: 70, Overrides: map[string]float64{"XX": 0.5}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown country must fail, got %v", err)
	}
	st, err := Normalize(Settings{MaxDiscountPct: 70, Overrides: map[string]float64{" in ": 0.333}})
	if err != nil || st.Overrides["IN"] != 0.33 {
		t.Fatalf("override must be upper-cased and rounded: %+v err=%v", st.Overrides, err)
	}
}
