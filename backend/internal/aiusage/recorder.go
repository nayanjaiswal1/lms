package aiusage

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/opsalert"
)

const (
	// alertPct is the share of the monthly budget that raises the early warning.
	alertPct = 80
	// TypeBudget is the notification type of a budget alert.
	TypeBudget = "ops.ai_budget"
	// budgetLink is where a recipient can see and change the budget.
	budgetLink     = "/platform/ai-usage/orgs"
	recordTimeout  = 5 * time.Second
	microsPerUSD   = 1_000_000
	maxBudgetMicro = 1_000_000 * microsPerUSD // $1M a month: beyond this a typo, not a budget
)

// Alerter is the slice of opsalert.Service the recorder uses.
type Alerter interface {
	NotifyPlatformAdmins(ctx context.Context, alert opsalert.Alert) error
	NotifyOrgAdmins(ctx context.Context, orgID string, alert opsalert.Alert) error
}

// Recorder is the ai.UsageSink backed by Postgres.
type Recorder struct {
	pool   *pgxpool.Pool
	prices Prices
	alerts Alerter
}

var _ ai.UsageSink = (*Recorder)(nil)

// NewRecorder prices calls with prices and raises budget alerts through alerts
// (nil disables alerting).
func NewRecorder(pool *pgxpool.Pool, prices Prices, alerts Alerter) *Recorder {
	return &Recorder{pool: pool, prices: prices, alerts: alerts}
}

// SetAlerts wires budget alerting once the notification service exists. Call it
// before the server starts serving; it is not safe to call concurrently with Record.
func (r *Recorder) SetAlerts(a Alerter) { r.alerts = a }

// monthStart is the first day of the current UTC month.
func monthStart(now time.Time) time.Time {
	n := now.UTC()
	return time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// CheckBudget returns ai.ErrBudgetExceeded once orgID's spend this month has
// reached its budget. An org without a budget is never limited. Concurrent calls
// that start before the last one is recorded can overshoot by their own cost.
func (r *Recorder) CheckBudget(ctx context.Context, orgID string) error {
	var budget, spent int64
	err := r.pool.QueryRow(ctx,
		`SELECT b.monthly_budget_micros, COALESCE(s.cost_micros, 0)
		   FROM ai_org_budgets b
		   LEFT JOIN ai_org_month_spend s ON s.org_id = b.org_id AND s.month = $2
		  WHERE b.org_id = $1`, orgID, monthStart(time.Now())).Scan(&budget, &spent)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("aiusage: check budget: %w", err)
	}
	if spent >= budget {
		return ai.ErrBudgetExceeded
	}
	return nil
}

// Record stores ev (raw row, daily rollup and the org's month spend) in one
// transaction. Failures are logged: metering never fails the AI call.
func (r *Recorder) Record(ctx context.Context, ev ai.UsageEvent) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	cost := int64(0)
	if ev.Outcome == ai.OutcomeOK {
		cost = r.prices.CostMicros(ev.Model, ev.InputTokens, ev.OutputTokens)
	}
	crossed, err := r.write(ctx, ev, cost)
	if err != nil {
		slog.ErrorContext(ctx, "aiusage: record failed", "org_id", ev.OrgID, "feature", ev.Feature, "error", err)
		return
	}
	if crossed != nil {
		r.alert(ctx, ev.OrgID, *crossed)
	}
}

// crossing says which budget threshold a call pushed the org past.
type crossing struct {
	pct          int
	spent, limit int64
	month        time.Time
}

func (r *Recorder) write(ctx context.Context, ev ai.UsageEvent, cost int64) (*crossing, error) {
	var org *string
	if ev.OrgID != "" {
		org = &ev.OrgID
	}
	var user *string
	if ev.UserID != "" {
		user = &ev.UserID
	}
	failures, quota, budget, calls := 0, 0, 0, 1
	switch ev.Outcome {
	case ai.OutcomeError:
		failures = 1
	case ai.OutcomeQuota:
		quota, calls = 1, 0
	case ai.OutcomeBudget:
		budget, calls = 1, 0
	}
	latency := int(ev.Latency.Milliseconds())
	if calls == 0 {
		latency = 0 // a rejected call never reached the provider
	}
	now := time.Now().UTC()

	var out *crossing
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO ai_usage_events (org_id, user_id, provider, model, feature, input_tokens, output_tokens, cost_micros, latency_ms, outcome)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			org, user, ev.Provider, ev.Model, ev.Feature, ev.InputTokens, ev.OutputTokens, cost, latency, ev.Outcome); err != nil {
			return fmt.Errorf("insert event: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO ai_usage_daily (day, org_id, model, feature, calls, failures, quota_hits, budget_hits,
			                             input_tokens, output_tokens, cost_micros, latency_ms_total)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			 ON CONFLICT (day, COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), model, feature)
			 DO UPDATE SET calls = ai_usage_daily.calls + EXCLUDED.calls,
			               failures = ai_usage_daily.failures + EXCLUDED.failures,
			               quota_hits = ai_usage_daily.quota_hits + EXCLUDED.quota_hits,
			               budget_hits = ai_usage_daily.budget_hits + EXCLUDED.budget_hits,
			               input_tokens = ai_usage_daily.input_tokens + EXCLUDED.input_tokens,
			               output_tokens = ai_usage_daily.output_tokens + EXCLUDED.output_tokens,
			               cost_micros = ai_usage_daily.cost_micros + EXCLUDED.cost_micros,
			               latency_ms_total = ai_usage_daily.latency_ms_total + EXCLUDED.latency_ms_total`,
			now.Format("2006-01-02"), org, ev.Model, ev.Feature, calls, failures, quota, budget,
			ev.InputTokens, ev.OutputTokens, cost, latency); err != nil {
			return fmt.Errorf("upsert daily: %w", err)
		}
		if org == nil || ev.Outcome != ai.OutcomeOK {
			return nil
		}
		var spent int64
		var limit *int64
		month := monthStart(now)
		if err := tx.QueryRow(ctx,
			`WITH up AS (
			   INSERT INTO ai_org_month_spend (org_id, month, cost_micros, calls) VALUES ($1, $2, $3, 1)
			   ON CONFLICT (org_id, month) DO UPDATE
			     SET cost_micros = ai_org_month_spend.cost_micros + EXCLUDED.cost_micros,
			         calls = ai_org_month_spend.calls + 1
			   RETURNING cost_micros)
			 SELECT up.cost_micros, (SELECT monthly_budget_micros FROM ai_org_budgets WHERE org_id = $1) FROM up`,
			*org, month, cost).Scan(&spent, &limit); err != nil {
			return fmt.Errorf("upsert month spend: %w", err)
		}
		if limit == nil {
			return nil
		}
		prev := spent - cost
		for _, pct := range []int{100, alertPct} { // highest first: one alert per call
			if prev*100 < *limit*int64(pct) && spent*100 >= *limit*int64(pct) {
				out = &crossing{pct: pct, spent: spent, limit: *limit, month: month}
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("aiusage: write: %w", err)
	}
	return out, nil
}

func usd(micros int64) string { return fmt.Sprintf("$%.2f", float64(micros)/microsPerUSD) }

// alert tells the org's admins and platform staff the budget threshold was
// crossed. The dedupe key makes a repeat within the same month a no-op.
func (r *Recorder) alert(ctx context.Context, orgID string, c crossing) {
	if r.alerts == nil {
		return
	}
	title := fmt.Sprintf("AI budget %d%% used", c.pct)
	if c.pct >= 100 {
		title = "AI budget reached: AI features are paused until next month"
	}
	a := opsalert.Alert{
		Type: TypeBudget, Title: title,
		Body:      fmt.Sprintf("%s of the %s monthly AI budget used.", usd(c.spent), usd(c.limit)),
		LinkURL:   budgetLink,
		DedupeKey: fmt.Sprintf("aibudget:%s:%s:%d", orgID, c.month.Format("2006-01"), c.pct),
		Priority:  notifications.PriorityHigh,
	}
	if err := r.alerts.NotifyPlatformAdmins(ctx, a); err != nil {
		slog.ErrorContext(ctx, "aiusage: platform budget alert failed", "org_id", orgID, "error", err)
	}
	a.LinkURL = "" // org admins cannot open the platform console
	if err := r.alerts.NotifyOrgAdmins(ctx, orgID, a); err != nil {
		slog.ErrorContext(ctx, "aiusage: org budget alert failed", "org_id", orgID, "error", err)
	}
}
