package aiusage

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/opsalert"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/llm"
)

type fakeAlerts struct{ titles []string }

func (f *fakeAlerts) NotifyPlatformAdmins(_ context.Context, a opsalert.Alert) error {
	f.titles = append(f.titles, "platform:"+a.Title)
	return nil
}

func (f *fakeAlerts) NotifyOrgAdmins(_ context.Context, _ string, a opsalert.Alert) error {
	f.titles = append(f.titles, "org:"+a.Title)
	return nil
}

type fixture struct {
	pool       *pgxpool.Pool
	rec        *Recorder
	svc        *Service
	alerts     *fakeAlerts
	org, actor string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testdb.New(t)
	f := &fixture{pool: pool, alerts: &fakeAlerts{}, svc: NewService(pool)}
	f.rec = NewRecorder(pool, Prices{fallback: Price{Input: 1, Output: 1}, byPrefix: map[string]Price{}}, f.alerts, 0)
	ctx := context.Background()
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('ai-org', 'AI Org') RETURNING id`).Scan(&f.org); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role, email_verified) VALUES ($1, 'Owner', 'super_admin', true) RETURNING id`,
		"owner@"+testdomain.Domain).Scan(&f.actor); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) call(outcome string, tokens int) {
	f.rec.Record(context.Background(), llm.UsageEvent{
		OrgID: f.org, Provider: "p", Model: "m", Feature: "feat", Outcome: outcome,
		InputTokens: tokens, OutputTokens: 0, Latency: 100 * time.Millisecond,
	})
}

func TestRecordRollsUp(t *testing.T) {
	f := newFixture(t)
	f.call(llm.OutcomeOK, 1000)
	f.call(llm.OutcomeOK, 500)
	f.call(llm.OutcomeError, 0)
	f.call(llm.OutcomeQuota, 0)
	f.call(llm.OutcomeBudget, 0)

	rep, err := f.svc.Overview(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	tt := rep.Totals
	if tt.Calls != 3 || tt.Failures != 1 || tt.QuotaHits != 1 || tt.BudgetHits != 1 || tt.CostMicros != 1500 || tt.AvgLatencyMS != 100 {
		t.Fatalf("totals = %+v", tt)
	}
	var raw int
	var month int64
	if err := f.pool.QueryRow(context.Background(),
		`SELECT (SELECT count(*) FROM ai_usage_events), (SELECT cost_micros FROM ai_org_month_spend WHERE org_id = $1)`, f.org).Scan(&raw, &month); err != nil {
		t.Fatal(err)
	}
	if raw != 5 || month != 1500 {
		t.Fatalf("raw rows %d, month spend %d; want 5 and 1500", raw, month)
	}
}

func TestBudgetEnforcedAndAlerted(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.rec.CheckBudget(ctx, f.org); err != nil {
		t.Fatalf("no budget set: %v", err)
	}
	ten := int64(1000)
	if err := f.svc.SetBudget(ctx, f.actor, f.org, &ten); err != nil {
		t.Fatal(err)
	}
	f.call(llm.OutcomeOK, 700)
	if len(f.alerts.titles) != 0 {
		t.Fatalf("alerted below 80%%: %v", f.alerts.titles)
	}
	f.call(llm.OutcomeOK, 100)
	f.call(llm.OutcomeOK, 50)
	if got := strings.Join(f.alerts.titles, "|"); got != "platform:AI budget 80% used|org:AI budget 80% used" {
		t.Fatalf("80%% alerts = %q", got)
	}
	if err := f.rec.CheckBudget(ctx, f.org); err != nil {
		t.Fatalf("under budget: %v", err)
	}
	f.call(llm.OutcomeOK, 200)
	if err := f.rec.CheckBudget(ctx, f.org); !errors.Is(err, llm.ErrBudgetExceeded) {
		t.Fatalf("over budget: %v", err)
	}
	if len(f.alerts.titles) != 4 {
		t.Fatalf("want 80%% and 100%% alerts to both audiences, got %v", f.alerts.titles)
	}
	if err := f.svc.SetBudget(ctx, f.actor, f.org, nil); err != nil {
		t.Fatal(err)
	}
	if err := f.rec.CheckBudget(ctx, f.org); err != nil {
		t.Fatalf("cleared budget still blocks: %v", err)
	}
	want := []string{"ai_budget.set ai_budget:" + f.org, "ai_budget.cleared ai_budget:" + f.org}
	if got := auditassert.Rows(t, f.pool, f.actor); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("audit = %v", got)
	}
}

func TestSetBudgetValidates(t *testing.T) {
	f := newFixture(t)
	zero := int64(0)
	if err := f.svc.SetBudget(context.Background(), f.actor, f.org, &zero); !errors.Is(err, ErrInvalidBudget) {
		t.Fatalf("zero budget: %v", err)
	}
	one := int64(1)
	if err := f.svc.SetBudget(context.Background(), f.actor, "00000000-0000-0000-0000-00000000dead", &one); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown org: %v", err)
	}
}

func TestByOrgReconcilesWithOverview(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.call(llm.OutcomeOK, 100)
	f.call(llm.OutcomeError, 0)
	f.rec.Record(ctx, llm.UsageEvent{Provider: "p", Model: "m", Feature: "feat", Outcome: llm.OutcomeError})
	f.rec.Record(ctx, llm.UsageEvent{Provider: "p", Model: "m", Feature: "feat", Outcome: llm.OutcomeOK, InputTokens: 10})

	over, err := f.svc.Overview(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	byOrg, err := f.svc.ByOrg(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	calls, failures := byOrg.Unattributed.Calls, byOrg.Unattributed.Failures
	for _, o := range byOrg.Items {
		calls += o.Calls
		failures += o.Failures
	}
	if calls != over.Totals.Calls || failures != over.Totals.Failures || calls != 4 || failures != 2 {
		t.Fatalf("by org calls %d failures %d, overview %+v", calls, failures, over.Totals)
	}
	if byOrg.Unattributed.Calls != 2 || byOrg.Unattributed.Failures != 1 {
		t.Fatalf("unattributed = %+v", byOrg.Unattributed)
	}
}

func TestDailyCapStopsEveryOrg(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.rec.dailyCapMicros = 1000
	const otherOrg = "00000000-0000-0000-0000-000000000001"

	f.call(llm.OutcomeOK, 999)
	if err := f.rec.CheckBudget(ctx, otherOrg); err != nil {
		t.Fatalf("under the cap: %v", err)
	}
	f.call(llm.OutcomeOK, 1)
	if err := f.rec.CheckBudget(ctx, otherOrg); !errors.Is(err, llm.ErrBudgetExceeded) {
		t.Fatalf("at the cap: %v", err)
	}
	if len(f.alerts.titles) != 1 || !strings.HasPrefix(f.alerts.titles[0], "platform:Daily AI spend cap") {
		t.Fatalf("alerts = %v", f.alerts.titles)
	}
	if err := f.rec.checkDailyCap(ctx, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("a new day starts at zero: %v", err)
	}
}
