# backend/internal/aiusage

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## prices.go

### `package`

Package aiusage records every LLM call (org, user, model, feature, tokens,
estimated cost, latency, outcome), enforces the optional per-org monthly
budget, rolls usage up to daily rows, and serves the /platform/ai-usage
reports. It implements ai.UsageSink.

### `type Price`

Price is a model's list price in USD per million tokens.

### `type Prices`

Prices maps a model-name prefix to its Price; the longest matching prefix
wins, so "claude-sonnet-4-6" also prices "claude-sonnet-4-6-20250929".

### `func ParsePrices`

ParsePrices reads the LLM_PRICES JSON object. Models it does not list cost
fallback. An empty raw string means every model costs fallback.

### `func (Prices) CostMicros`

CostMicros estimates the cost of one call in USD micro-dollars: tokens times
USD per million tokens is exactly micro-dollars.

## prices_test.go

### `func TestCostMicros`

longest prefix wins, dated suffix still matches

shorter prefix

fallback

0.9 + 2.5 rounds, never truncates to 0

## recorder.go

### `const alertPct, TypeBudget, budgetLink, ...`

alertPct is the share of the monthly budget that raises the early warning.

TypeBudget is the notification type of a budget alert.

budgetLink is where a recipient can see and change the budget.

$1M a month: beyond this a typo, not a budget

### `type Alerter`

Alerter is the slice of opsalert.Service the recorder uses.

### `type Recorder`

Recorder is the ai.UsageSink backed by Postgres.

### `func NewRecorder`

NewRecorder prices calls with prices and raises budget alerts through alerts
(nil disables alerting).

### `func (Recorder) SetAlerts`

SetAlerts wires budget alerting once the notification service exists. Call it
before the server starts serving; it is not safe to call concurrently with Record.

### `func monthStart`

monthStart is the first day of the current UTC month.

### `func (Recorder) CheckBudget`

CheckBudget returns ai.ErrBudgetExceeded once orgID's spend this month has
reached its budget. An org without a budget is never limited. Concurrent calls
that start before the last one is recorded can overshoot by their own cost.
The platform-wide daily cap is checked first.

### `func (Recorder) checkDailyCap`

The runaway guard over every org together (`LLM_GLOBAL_DAILY_BUDGET_USD`, 0 = off): sums today's (UTC) rollup rows
and refuses once the cap is reached, with one platform alert a day.
ponytail: the kit's usage provider calls CheckBudget only when the call carries an org, so calls without one are
counted but never stopped; covering them needs a kit change.

### `func (Recorder) Record`

Record stores ev (raw row, daily rollup and the org's month spend) in one
transaction. Failures are logged: metering never fails the AI call.

### `type crossing`

crossing says which budget threshold a call pushed the org past.

### `func (Recorder) write`

a rejected call never reached the provider

highest first: one alert per call

### `func (Recorder) alert`

alert tells the org's admins and platform staff the budget threshold was
crossed. The dedupe key makes a repeat within the same month a no-op.

org admins cannot open the platform console

## recorder_db_test.go

### `func TestRecordRollsUp`

One cost is counted once across the raw row, the daily rollup and the month spend;
quota and budget rejections count as hits, not calls or cost.

### `func TestBudgetEnforcedAndAlerted`

The budget blocks once spent, alerts once at 80% and once at 100%, and clearing it lifts the block.

800 = 80%

850: still the same threshold, no second alert

1050 >= 1000

## report.go

### `var ErrNotFound`

ErrNotFound is returned when the org does not exist.

### `var ErrInvalidBudget`

ErrInvalidBudget is returned for a budget that is not a positive amount in range.

### `const actionBudgetSet, actionBudgetCleared, topOrgs`

topOrgs bounds the by-org report; ponytail: a platform with more than this
many active orgs sees only the biggest spenders: add a cursor if that bites.

### `type Service`

Service reads the reports and edits budgets.

### `type Totals`

Totals sums a range. Costs are USD micro-dollars.

### `type DayPoint`

DayPoint is one day of the series.

### `type Slice`

Slice is usage grouped by one dimension (model, feature or org).

### `type Report`

Report is the overview payload.

### `func (Service) Overview`

Overview returns totals, the per-day series (newest first) and spend by model and feature
for the last days UTC days, today included.

### `func (Service) slices`

slices groups by a fixed column name (never user input).

### `type OrgUsage`

OrgUsage is one org's spend, with its budget and this month's spend against it.

BudgetMicros is nil when the org has no monthly budget.

### `type OrgReport`

OrgReport is the by-org payload: the ranked orgs plus Unattributed, the calls
recorded without an org (background jobs enqueued without one, platform tasks).
Items plus Unattributed add up to the overview totals, failed calls included.

### `func (Service) ByOrg`

ByOrg ranks orgs by spend over the last days days (top topOrgs). Orgs with a
budget are included even when idle so staff can find and edit them. Calls with
no org are summed into Unattributed rather than dropped, so the page never says
"no AI used" while the overview shows calls.

### `func (Service) SetBudget`

SetBudget sets orgID's monthly budget, or removes it when micros is nil, and
audits the change in the same transaction. The budget applies from the next call.

## routes.go

### `type Router`

Router mounts the platform AI usage endpoints.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF). Platform staff read; only the
platform owner changes budgets, since a budget switches AI off for an org.

### `func (Router) setBudget`

MonthlyBudgetUSD null removes the budget.
