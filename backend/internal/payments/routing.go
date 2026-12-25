package payments

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/geo"
	"github.com/mindforge/backend/internal/platformsettings"
)

const maxRoutingRules = 50

var (
	ErrUnsupportedRoute = errors.New("payments: no gateway takes this currency in this country")
	ErrInvalidRouting   = errors.New("payments: invalid gateway rules")

	currencyCode   = regexp.MustCompile(`^[A-Z]{3}$`)
	knownProviders = []string{"stripe", "razorpay", "stub"}
)

type RoutingRule struct {
	Countries  []string `json:"countries"`
	Currencies []string `json:"currencies"`
	Provider   string   `json:"provider"`
}

func (r RoutingRule) matches(country, currency string) bool {
	return (len(r.Countries) == 0 || slices.Contains(r.Countries, country)) &&
		(len(r.Currencies) == 0 || slices.Contains(r.Currencies, strings.ToUpper(currency)))
}

type Routing struct {
	Rules []RoutingRule `json:"rules"`
}

func (rt Routing) Normalize() (Routing, error) {
	if len(rt.Rules) > maxRoutingRules {
		return Routing{}, fmt.Errorf("%w: at most %d rules", ErrInvalidRouting, maxRoutingRules)
	}
	out := Routing{Rules: make([]RoutingRule, 0, len(rt.Rules))}
	for i, r := range rt.Rules {
		n := RoutingRule{Provider: strings.ToLower(strings.TrimSpace(r.Provider)), Countries: upperAll(r.Countries), Currencies: upperAll(r.Currencies)}
		if !slices.Contains(knownProviders, n.Provider) {
			return Routing{}, fmt.Errorf("%w: rule %d: unknown gateway %q", ErrInvalidRouting, i+1, r.Provider)
		}
		for _, c := range n.Countries {
			if !geo.Valid(c) {
				return Routing{}, fmt.Errorf("%w: rule %d: %q is not a country code", ErrInvalidRouting, i+1, c)
			}
		}
		for _, c := range n.Currencies {
			if !currencyCode.MatchString(c) {
				return Routing{}, fmt.Errorf("%w: rule %d: %q is not a currency code", ErrInvalidRouting, i+1, c)
			}
		}
		out.Rules = append(out.Rules, n)
	}
	return out, nil
}

func upperAll(in []string) []string {
	out := []string{}
	for _, s := range in {
		s = strings.ToUpper(strings.TrimSpace(s))
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

type RouteFunc func(ctx context.Context, userID string) (rules Routing, country string, err error)

func (r *Registry) SetRouting(f RouteFunc) { r.route = f }

func (r *Registry) Candidates(ctx context.Context, userID, currency, requested string) ([]Provider, error) {
	var rules Routing
	var country string
	if r.route != nil {
		var err error
		if rules, country, err = r.route(ctx, userID); err != nil {
			return nil, fmt.Errorf("payments: routing: %w", err)
		}
	}
	return r.pick(rules, country, currency, requested)
}

func (r *Registry) pick(rules Routing, country, currency, requested string) ([]Provider, error) {
	var asked Provider
	if requested != "" {
		p, err := r.Get(requested)
		if err != nil {
			return nil, err
		}
		asked = p
	}
	names := make([]string, 0, len(r.order)+1)
	if len(rules.Rules) == 0 {
		if asked != nil {
			return []Provider{asked}, nil
		}
		names = append(append(names, r.defaultName), r.order...)
	}
	for _, rule := range rules.Rules {
		if rule.matches(country, currency) {
			names = append(names, rule.Provider)
		}
	}
	out := []Provider{}
	seen := map[string]bool{}
	for _, name := range names {
		if p, ok := r.byName[name]; ok && !seen[name] {
			seen[name] = true
			out = append(out, p)
		}
	}
	switch {
	case len(r.byName) == 0:
		return nil, ErrUnknownProvider
	case len(out) == 0, asked != nil && !seen[asked.Name()]:
		return nil, fmt.Errorf("%w: %s in %q", ErrUnsupportedRoute, currency, country)
	case asked != nil:
		out = Prefer(out, asked.Name())
	}
	return out, nil
}

func Prefer[P Provider](providers []P, name string) []P {
	out := slices.Clone(providers)
	slices.SortStableFunc(out, func(a, b P) int {
		switch {
		case a.Name() == b.Name():
			return 0
		case a.Name() == name:
			return -1
		case b.Name() == name:
			return 1
		}
		return 0
	})
	return out
}

func TryCheckout[P Provider](ctx context.Context, providers []P, start func(P) (Checkout, error)) (P, Checkout, error) {
	var none P
	var failed error
	for _, p := range providers {
		co, err := start(p)
		if err == nil {
			return p, co, nil
		}
		slog.ErrorContext(ctx, "payments: gateway failed to start a checkout", "provider", p.Name(), "err", err)
		failed = errors.Join(failed, err)
		if ctx.Err() != nil {
			break
		}
	}
	if failed == nil {
		failed = ErrUnknownProvider
	}
	return none, Checkout{}, failed
}

func LoadRouting(ctx context.Context, pool *pgxpool.Pool) (Routing, error) {
	rt := Routing{Rules: []RoutingRule{}}
	_, err := platformsettings.ReadJSON(ctx, pool, platformsettings.KeyPaymentRouting, &rt)
	return rt, err
}

func SaveRouting(ctx context.Context, pool *pgxpool.Pool, rt Routing, actorID string) (Routing, error) {
	rt, err := rt.Normalize()
	if err != nil {
		return Routing{}, err
	}
	return rt, platformsettings.SaveJSON(ctx, pool, platformsettings.KeyPaymentRouting, "payment_routing.set", actorID, rt)
}

func RouteFrom(pool *pgxpool.Pool) RouteFunc {
	return func(ctx context.Context, userID string) (Routing, string, error) {
		rt, err := LoadRouting(ctx, pool)
		if err != nil || len(rt.Rules) == 0 {
			return rt, "", err
		}
		country := geo.Country(ctx)
		if userID != "" {
			var billing string
			err := pool.QueryRow(ctx, `SELECT country FROM billing_profiles WHERE user_id = $1`, userID).Scan(&billing)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return rt, "", fmt.Errorf("payments: billing country: %w", err)
			}
			if billing != "" {
				country = billing
			}
		}
		return rt, country, nil
	}
}
