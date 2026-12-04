package payments

import (
	"log/slog"

	"github.com/mindforge/backend/internal/config"
)

type Registry struct {
	byName      map[string]Provider
	defaultName string
}

func NewRegistry(defaultName string, providers ...Provider) *Registry {
	byName := make(map[string]Provider, len(providers))
	for _, p := range providers {
		byName[p.Name()] = p
	}
	if defaultName == "" {
		for name := range byName {
			defaultName = name
			break
		}
	}
	return &Registry{byName: byName, defaultName: defaultName}
}

func (r *Registry) Get(name string) (Provider, error) {
	if name == "" {
		name = r.defaultName
	}
	p, ok := r.byName[name]
	if !ok {
		return nil, ErrUnknownProvider
	}
	return p, nil
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.byName))
	for name := range r.byName {
		names = append(names, name)
	}
	return names
}

func FromConfig(cfg *config.Config) *Registry {
	var providers []Provider

	if cfg.StripeSecretKey != "" {
		providers = append(providers, NewStripeProvider(cfg.StripeSecretKey, cfg.StripeWebhookSecret))
	}
	if cfg.RazorpayKeyID != "" {
		providers = append(providers, NewRazorpayProvider(cfg.RazorpayKeyID, cfg.RazorpayKeySecret, cfg.RazorpayWebhookSecret))
	}
	if len(providers) == 0 && !cfg.IsProd() {
		providers = append(providers, NewStubProvider())
	}

	reg := NewRegistry(cfg.PaymentsDefaultProvider, providers...)
	slog.Info("payments providers registered", "providers", reg.Names(), "default", reg.defaultName)
	return reg
}
