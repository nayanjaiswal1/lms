package ppp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/geo"
)

const (
	PermManage           = "payments.manage_regional_pricing"
	DefaultMinDiscount   = 10
	DefaultMaxDiscount   = 70
	MaxAllowedDiscount   = 90
	DiscountTypePPP      = "ppp"
	DiscountTypeCoupon   = "coupon"
	FailureCountryChange = "ppp_country_mismatch"
)

var ErrInvalid = errors.New("ppp: invalid settings")

type Settings struct {
	Enabled        bool               `json:"enabled"`
	MinDiscountPct int                `json:"min_discount_pct"`
	MaxDiscountPct int                `json:"max_discount_pct"`
	Overrides      map[string]float64 `json:"overrides"`
}

type Country struct {
	Code        string  `json:"code"`
	Factor      float64 `json:"factor"`
	Default     float64 `json:"default"`
	DiscountPct int     `json:"discount_pct"`
}

type Quote struct {
	Country       string `json:"country"`
	Percent       int    `json:"percent"`
	OriginalCents int    `json:"original_cents"`
	AmountCents   int    `json:"amount_cents"`
}

func DiscountPct(factor float64, minPct, maxPct int) int {
	if factor <= 0 || factor >= 1 {
		return 0
	}
	pct := int(math.Round((1 - factor) * 100))
	if pct < minPct {
		return 0
	}
	return min(pct, maxPct)
}

func Apply(baseCents, pct int) int {
	return int(math.Round(float64(baseCents) * float64(100-pct) / 100))
}

func defaults(s Settings) Settings {
	if s.MinDiscountPct == 0 && s.MaxDiscountPct == 0 {
		s.MinDiscountPct, s.MaxDiscountPct = DefaultMinDiscount, DefaultMaxDiscount
	}
	if s.Overrides == nil {
		s.Overrides = map[string]float64{}
	}
	return s
}

func Normalize(s Settings) (Settings, error) {
	if s.MinDiscountPct < 0 || s.MaxDiscountPct < 1 || s.MaxDiscountPct > MaxAllowedDiscount || s.MinDiscountPct > s.MaxDiscountPct {
		return s, fmt.Errorf("%w: The largest discount must be from 1 to %d, and the smallest can't be above it.", ErrInvalid, MaxAllowedDiscount)
	}
	out := make(map[string]float64, len(s.Overrides))
	for code, f := range s.Overrides {
		code = strings.ToUpper(strings.TrimSpace(code))
		if !geo.Valid(code) {
			return s, fmt.Errorf("%w: %q isn't a country code we know. Use a two-letter code, like IN.", ErrInvalid, code)
		}
		if f <= 0 || f > 1 {
			return s, fmt.Errorf("%w: The price factor for %s must be above 0 and at most 1.", ErrInvalid, code)
		}
		out[code] = math.Round(f*100) / 100
	}
	s.Overrides = out
	return s, nil
}

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (s *Service) Settings(ctx context.Context, orgID string) (Settings, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT ppp FROM org_settings WHERE org_id = $1`, orgID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaults(Settings{}), nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("ppp: settings: %w", err)
	}
	var st Settings
	if err := json.Unmarshal(raw, &st); err != nil {
		return Settings{}, fmt.Errorf("ppp: settings: decode: %w", err)
	}
	return defaults(st), nil
}

func (s *Service) SaveSettings(ctx context.Context, orgID, actorID string, st Settings) (Settings, error) {
	st, err := Normalize(st)
	if err != nil {
		return st, err
	}
	raw, err := json.Marshal(st)
	if err != nil {
		return st, fmt.Errorf("ppp: save: encode: %w", err)
	}
	if _, err := s.pool.Exec(ctx,
		`WITH prev AS (SELECT ppp FROM org_settings WHERE org_id = $1),
		      saved AS (
		        INSERT INTO org_settings (org_id, ppp, updated_at) VALUES ($1, $2::jsonb, now())
		        ON CONFLICT (org_id) DO UPDATE SET ppp = EXCLUDED.ppp, updated_at = now()
		        RETURNING org_id)
		 INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state, created_at)
		 SELECT org_id, $3::uuid, 'regional_pricing.update', 'org', org_id, (SELECT ppp FROM prev), $2::jsonb, now() FROM saved`,
		orgID, raw, actorID); err != nil {
		return st, fmt.Errorf("ppp: save: %w", err)
	}
	return st, nil
}

func (s *Service) Countries(ctx context.Context, st Settings) ([]Country, error) {
	rows, err := s.pool.Query(ctx, `SELECT country_code, factor::float8 FROM ppp_factors ORDER BY factor, country_code`)
	if err != nil {
		return nil, fmt.Errorf("ppp: countries: %w", err)
	}
	defer rows.Close()
	out := []Country{}
	seen := map[string]bool{}
	for rows.Next() {
		var c Country
		if err := rows.Scan(&c.Code, &c.Default); err != nil {
			return nil, fmt.Errorf("ppp: countries: scan: %w", err)
		}
		c.Factor = c.Default
		if f, ok := st.Overrides[c.Code]; ok {
			c.Factor = f
		}
		c.DiscountPct = DiscountPct(c.Factor, st.MinDiscountPct, st.MaxDiscountPct)
		seen[c.Code] = true
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ppp: countries: %w", err)
	}
	for code, f := range st.Overrides {
		if !seen[code] {
			out = append(out, Country{Code: code, Factor: f, Default: 1, DiscountPct: DiscountPct(f, st.MinDiscountPct, st.MaxDiscountPct)})
		}
	}
	return out, nil
}

func (s *Service) QuoteCourse(ctx context.Context, orgID, courseID string, baseCents int) (Quote, error) {
	q := Quote{OriginalCents: baseCents, AmountCents: baseCents}
	country := geo.Country(ctx)
	if country == "" || baseCents <= 0 {
		return q, nil
	}
	q.Country = country
	st, err := s.Settings(ctx, orgID)
	if err != nil || !st.Enabled {
		return q, err
	}
	var courseOn bool
	var factor *float64
	err = s.pool.QueryRow(ctx,
		`SELECT c.ppp_enabled, (SELECT factor::float8 FROM ppp_factors WHERE country_code = $3)
		   FROM courses c WHERE c.id = $1 AND c.org_id = $2`, courseID, orgID, country,
	).Scan(&courseOn, &factor)
	if errors.Is(err, pgx.ErrNoRows) {
		return q, nil
	}
	if err != nil {
		return q, fmt.Errorf("ppp: quote: %w", err)
	}
	if !courseOn {
		return q, nil
	}
	f := 1.0
	if factor != nil {
		f = *factor
	}
	if o, ok := st.Overrides[country]; ok {
		f = o
	}
	q.Percent = DiscountPct(f, st.MinDiscountPct, st.MaxDiscountPct)
	q.AmountCents = Apply(baseCents, q.Percent)
	return q, nil
}

type Price struct {
	AmountCents   int
	DiscountCents int
	DiscountType  string
	PPPPercent    int
}

func Best(baseCents int, q Quote, couponDiscountCents int) Price {
	pppDiscount := baseCents - q.AmountCents
	switch {
	case pppDiscount > 0 && pppDiscount >= couponDiscountCents:
		return Price{AmountCents: q.AmountCents, DiscountCents: pppDiscount, DiscountType: DiscountTypePPP, PPPPercent: q.Percent}
	case couponDiscountCents > 0:
		return Price{AmountCents: max(baseCents-couponDiscountCents, 0), DiscountCents: min(couponDiscountCents, baseCents), DiscountType: DiscountTypeCoupon}
	default:
		return Price{AmountCents: baseCents}
	}
}
