package payments

import (
	"context"
	"errors"
	"testing"
)

type named struct {
	*StubProvider
	name string
	down bool
}

func (n named) Name() string { return n.name }

func (n named) CreateCheckout(context.Context, CheckoutParams) (Checkout, error) {
	if n.down {
		return Checkout{}, errors.New("down")
	}
	return Checkout{ProviderRef: n.name}, nil
}

func TestPickFollowsTheRulesAndFallsBack(t *testing.T) {
	both := NewRegistry("razorpay", named{name: "stripe"}, named{name: "razorpay"})
	onlyStripe := NewRegistry("razorpay", named{name: "stripe"})
	rules := Routing{Rules: []RoutingRule{
		{Countries: []string{"IN"}, Currencies: []string{"INR"}, Provider: "razorpay"},
		{Currencies: []string{"USD", "INR"}, Provider: "stripe"},
	}}
	for name, tc := range map[string]struct {
		reg                          *Registry
		rules                        Routing
		country, currency, requested string
		want                         []string
		err                          error
	}{
		"no rules keeps the default first":     {both, Routing{}, "", "INR", "", []string{"razorpay", "stripe"}, nil},
		"no rules honours the request":         {both, Routing{}, "", "INR", "stripe", []string{"stripe"}, nil},
		"rule order gives primary and backup":  {both, rules, "IN", "INR", "", []string{"razorpay", "stripe"}, nil},
		"primary not configured":               {onlyStripe, rules, "IN", "INR", "", []string{"stripe"}, nil},
		"other country":                        {both, rules, "US", "INR", "", []string{"stripe"}, nil},
		"unsupported currency":                 {both, rules, "US", "EUR", "", nil, ErrUnsupportedRoute},
		"request against the rules is refused": {both, rules, "US", "USD", "razorpay", nil, ErrUnsupportedRoute},
		"unknown gateway":                      {both, rules, "US", "USD", "paypal", nil, ErrUnknownProvider},
		"nothing configured":                   {NewRegistry(""), rules, "IN", "INR", "", nil, ErrUnknownProvider},
	} {
		got, err := tc.reg.pick(tc.rules, tc.country, tc.currency, tc.requested)
		if !errors.Is(err, tc.err) || len(got) != len(tc.want) {
			t.Errorf("%s: %v, %v", name, got, err)
			continue
		}
		for i := range got {
			if got[i].Name() != tc.want[i] {
				t.Errorf("%s: gateway %d = %s, want %s", name, i, got[i].Name(), tc.want[i])
			}
		}
	}
}

func TestTryCheckoutUsesTheNextGatewayWhenOneIsDown(t *testing.T) {
	start := func(p Provider) (Checkout, error) { return p.CreateCheckout(context.Background(), CheckoutParams{}) }
	used, co, err := TryCheckout(context.Background(), []Provider{named{name: "razorpay", down: true}, named{name: "stripe"}}, start)
	if err != nil || used.Name() != "stripe" || co.ProviderRef != "stripe" {
		t.Fatalf("got %v %+v %v", used, co, err)
	}
	if _, _, err := TryCheckout(context.Background(), []Provider{named{name: "razorpay", down: true}}, start); err == nil {
		t.Fatal("every gateway down must be an error")
	}
}
