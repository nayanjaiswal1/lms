package aiusage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit"
)

// ErrNotFound is returned when the org does not exist.
var ErrNotFound = errors.New("aiusage: not found")

// ErrInvalidBudget is returned for a budget that is not a positive amount in range.
var ErrInvalidBudget = errors.New("aiusage: invalid budget")

const (
	actionBudgetSet     = "ai_budget.set"
	actionBudgetCleared = "ai_budget.cleared"

	// topOrgs bounds the by-org report; ponytail: a platform with more than this
	// many active orgs sees only the biggest spenders: add a cursor if that bites.
	topOrgs = 100
)

// Service reads the reports and edits budgets.
type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Totals sums a range. Costs are USD micro-dollars.
type Totals struct {
	Calls        int64 `json:"calls"`
	Failures     int64 `json:"failures"`
	QuotaHits    int64 `json:"quota_hits"`
	BudgetHits   int64 `json:"budget_hits"`
	InputTokens  int64 `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
	CostMicros   int64 `json:"cost_micros"`
	AvgLatencyMS int64 `json:"avg_latency_ms"`
}

// DayPoint is one day of the series.
type DayPoint struct {
	Day string `json:"day"`
	Totals
}

// Slice is usage grouped by one dimension (model, feature or org).
type Slice struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Totals
}

// Report is the overview payload.
type Report struct {
	Days      int        `json:"days"`
	Totals    Totals     `json:"totals"`
	Series    []DayPoint `json:"series"`
	ByModel   []Slice    `json:"by_model"`
	ByFeature []Slice    `json:"by_feature"`
}

const totalsCols = `COALESCE(sum(calls), 0)::bigint AS calls, COALESCE(sum(failures), 0)::bigint AS failures,
	COALESCE(sum(quota_hits), 0)::bigint AS quota_hits, COALESCE(sum(budget_hits), 0)::bigint AS budget_hits,
	COALESCE(sum(input_tokens), 0)::bigint AS input_tokens, COALESCE(sum(output_tokens), 0)::bigint AS output_tokens,
	COALESCE(sum(cost_micros), 0)::bigint AS cost_micros,
	CASE WHEN sum(calls) > 0 THEN (sum(latency_ms_total) / sum(calls))::bigint ELSE 0 END AS avg_latency_ms`

func (t *Totals) scan(row pgx.Row, lead ...any) error {
	return row.Scan(append(lead, &t.Calls, &t.Failures, &t.QuotaHits, &t.BudgetHits, &t.InputTokens, &t.OutputTokens, &t.CostMicros, &t.AvgLatencyMS)...)
}

const since = `day >= (now() AT TIME ZONE 'UTC')::date - ($1::int - 1)`

// Overview returns totals, the per-day series (newest first) and spend by model and feature
// for the last days UTC days, today included.
func (s *Service) Overview(ctx context.Context, days int) (Report, error) {
	rep := Report{Days: days, Series: []DayPoint{}, ByModel: []Slice{}, ByFeature: []Slice{}}
	if err := rep.Totals.scan(s.pool.QueryRow(ctx, `SELECT `+totalsCols+` FROM ai_usage_daily WHERE `+since, days)); err != nil {
		return rep, fmt.Errorf("aiusage: totals: %w", err)
	}
	rows, err := s.pool.Query(ctx, `SELECT to_char(day, 'YYYY-MM-DD'), `+totalsCols+`
		FROM ai_usage_daily WHERE `+since+` GROUP BY day ORDER BY day DESC`, days)
	if err != nil {
		return rep, fmt.Errorf("aiusage: series: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var p DayPoint
		if err := p.scan(rows, &p.Day); err != nil {
			return rep, fmt.Errorf("aiusage: scan series: %w", err)
		}
		rep.Series = append(rep.Series, p)
	}
	if err := rows.Err(); err != nil {
		return rep, fmt.Errorf("aiusage: series: %w", err)
	}
	if rep.ByModel, err = s.slices(ctx, "model", days); err != nil {
		return rep, err
	}
	if rep.ByFeature, err = s.slices(ctx, "feature", days); err != nil {
		return rep, err
	}
	return rep, nil
}

// slices groups by a fixed column name (never user input).
func (s *Service) slices(ctx context.Context, col string, days int) ([]Slice, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+col+`, `+totalsCols+`
		FROM ai_usage_daily WHERE `+since+` GROUP BY `+col+` ORDER BY sum(cost_micros) DESC, `+col, days)
	if err != nil {
		return nil, fmt.Errorf("aiusage: by %s: %w", col, err)
	}
	defer rows.Close()
	out := []Slice{}
	for rows.Next() {
		var sl Slice
		if err := sl.scan(rows, &sl.Key); err != nil {
			return nil, fmt.Errorf("aiusage: scan by %s: %w", col, err)
		}
		sl.Name = sl.Key
		out = append(out, sl)
	}
	return out, rows.Err()
}

// OrgUsage is one org's spend, with its budget and this month's spend against it.
type OrgUsage struct {
	OrgID   string `json:"org_id"`
	OrgName string `json:"org_name"`
	Totals
	// BudgetMicros is nil when the org has no monthly budget.
	BudgetMicros     *int64 `json:"budget_micros"`
	MonthSpentMicros int64  `json:"month_spent_micros"`
}

// ByOrg ranks orgs by spend over the last days days (top topOrgs). Orgs with a
// budget are included even when idle so staff can find and edit them.
func (s *Service) ByOrg(ctx context.Context, days int) ([]OrgUsage, error) {
	rows, err := s.pool.Query(ctx, `
		WITH u AS (
		  SELECT org_id, `+totalsCols+` FROM ai_usage_daily
		   WHERE org_id IS NOT NULL AND `+since+` GROUP BY org_id)
		SELECT o.id::text, o.name,
		       COALESCE(u.calls, 0), COALESCE(u.failures, 0), COALESCE(u.quota_hits, 0), COALESCE(u.budget_hits, 0),
		       COALESCE(u.input_tokens, 0), COALESCE(u.output_tokens, 0), COALESCE(u.cost_micros, 0), COALESCE(u.avg_latency_ms, 0),
		       b.monthly_budget_micros, COALESCE(m.cost_micros, 0)
		  FROM organizations o
		  LEFT JOIN u ON u.org_id = o.id
		  LEFT JOIN ai_org_budgets b ON b.org_id = o.id
		  LEFT JOIN ai_org_month_spend m ON m.org_id = o.id AND m.month = $2
		 WHERE u.org_id IS NOT NULL OR b.org_id IS NOT NULL
		 ORDER BY COALESCE(u.cost_micros, 0) DESC, o.name, o.id
		 LIMIT $3`, days, monthStart(time.Now()), topOrgs)
	if err != nil {
		return nil, fmt.Errorf("aiusage: by org: %w", err)
	}
	defer rows.Close()
	out := []OrgUsage{}
	for rows.Next() {
		var o OrgUsage
		if err := rows.Scan(&o.OrgID, &o.OrgName, &o.Calls, &o.Failures, &o.QuotaHits, &o.BudgetHits,
			&o.InputTokens, &o.OutputTokens, &o.CostMicros, &o.AvgLatencyMS, &o.BudgetMicros, &o.MonthSpentMicros); err != nil {
			return nil, fmt.Errorf("aiusage: scan by org: %w", err)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// SetBudget sets orgID's monthly budget, or removes it when micros is nil, and
// audits the change in the same transaction. The budget applies from the next call.
func (s *Service) SetBudget(ctx context.Context, actorID, orgID string, micros *int64) error {
	if micros != nil && (*micros <= 0 || *micros > maxBudgetMicro) {
		return ErrInvalidBudget
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM organizations WHERE id = $1)`, orgID).Scan(&exists); err != nil {
			return fmt.Errorf("aiusage: load org: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		var before *int64
		err := tx.QueryRow(ctx, `SELECT monthly_budget_micros FROM ai_org_budgets WHERE org_id = $1 FOR UPDATE`, orgID).Scan(&before)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("aiusage: load budget: %w", err)
		}
		action := actionBudgetSet
		if micros == nil {
			action = actionBudgetCleared
			_, err = tx.Exec(ctx, `DELETE FROM ai_org_budgets WHERE org_id = $1`, orgID)
		} else {
			_, err = tx.Exec(ctx,
				`INSERT INTO ai_org_budgets (org_id, monthly_budget_micros, updated_by) VALUES ($1, $2, $3)
				 ON CONFLICT (org_id) DO UPDATE SET monthly_budget_micros = EXCLUDED.monthly_budget_micros,
				   updated_by = EXCLUDED.updated_by, updated_at = now()`, orgID, *micros, actorID)
		}
		if err != nil {
			return fmt.Errorf("aiusage: write budget: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: action, TargetType: platformaudit.TargetAIBudget, TargetID: orgID,
			Before: map[string]*int64{"monthly_budget_micros": before},
			After:  map[string]*int64{"monthly_budget_micros": micros},
		})
	})
}
