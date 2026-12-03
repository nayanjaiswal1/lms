package ai

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// ErrBudgetExceeded is returned when the caller's org has spent its monthly AI budget.
var ErrBudgetExceeded = errors.New("ai: org monthly budget exceeded")

// Usage outcomes.
const (
	OutcomeOK     = "ok"
	OutcomeError  = "error"
	OutcomeQuota  = "quota"
	OutcomeBudget = "budget"
)

// UnknownFeature is recorded for calls that name no feature.
const UnknownFeature = "unknown"

// UsageEvent is one LLM call attempt, handed to a UsageSink.
type UsageEvent struct {
	OrgID, UserID, Provider, Model, Feature, Outcome string
	InputTokens, OutputTokens                        int
	Latency                                          time.Duration
}

// UsageSink stores usage and enforces the per-org monthly budget.
type UsageSink interface {
	// CheckBudget returns ErrBudgetExceeded when orgID has used up its monthly budget.
	CheckBudget(ctx context.Context, orgID string) error
	// Record stores ev; it must not fail the call, so it reports nothing.
	Record(ctx context.Context, ev UsageEvent)
}

type orgCtxKey struct{}

// WithOrg attributes LLM calls made with the returned context to orgID, for
// usage tracking and the org's monthly budget.
func WithOrg(ctx context.Context, orgID string) context.Context {
	return context.WithValue(ctx, orgCtxKey{}, orgID)
}

// OrgFrom returns the org set by WithOrg, or "".
func OrgFrom(ctx context.Context) string {
	id, _ := ctx.Value(orgCtxKey{}).(string)
	return id
}

// UsageProvider wraps an LLMProvider (normally the QuotaProvider) to enforce the
// org budget before a call and record every attempt after it.
type UsageProvider struct {
	LLMProvider
	sink     UsageSink
	provider string
	model    string
}

// NewUsageProvider records calls to sink under provider/model (the configured
// names, used when the response does not echo a model).
func NewUsageProvider(inner LLMProvider, sink UsageSink, provider, model string) *UsageProvider {
	return &UsageProvider{LLMProvider: inner, sink: sink, provider: provider, model: model}
}

// Complete checks the org budget, delegates, and records the outcome.
func (u *UsageProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	if !u.LLMProvider.Available() {
		return u.LLMProvider.Complete(ctx, req)
	}
	ev := UsageEvent{OrgID: OrgFrom(ctx), Provider: u.provider, Model: u.model, Feature: req.Feature}
	if qc, ok := ctx.Value(quotaCtxKey{}).(quotaCtx); ok {
		ev.UserID = qc.userID
	}
	if ev.Feature == "" {
		ev.Feature = UnknownFeature
	}

	if ev.OrgID != "" {
		if err := u.sink.CheckBudget(ctx, ev.OrgID); err != nil {
			if !errors.Is(err, ErrBudgetExceeded) {
				// Metering must not take AI down: an unreadable budget fails open.
				slog.ErrorContext(ctx, "ai: budget check failed", "org_id", ev.OrgID, "error", err)
			} else {
				if qc, ok := ctx.Value(quotaCtxKey{}).(quotaCtx); ok {
					qc.trip.tripped.Store(true)
					qc.trip.budget.Store(true)
				}
				ev.Outcome = OutcomeBudget
				u.sink.Record(ctx, ev)
				return CompletionResponse{}, err
			}
		}
	}

	start := time.Now()
	resp, err := u.LLMProvider.Complete(ctx, req)
	ev.Latency = time.Since(start)
	switch {
	case errors.Is(err, ErrQuotaExceeded):
		ev.Outcome = OutcomeQuota
		ev.Latency = 0
	case err != nil:
		ev.Outcome = OutcomeError
	default:
		ev.Outcome = OutcomeOK
		ev.InputTokens, ev.OutputTokens = resp.Usage.InputTokens, resp.Usage.OutputTokens
		if resp.Model != "" {
			ev.Model = resp.Model
		}
	}
	u.sink.Record(ctx, ev)
	return resp, err
}
