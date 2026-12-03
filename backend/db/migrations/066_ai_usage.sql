-- AI usage and cost tracking. One raw row per LLM call attempt (kept for
-- AI_USAGE_RAW_RETENTION_DAYS, then purged by retention.purge), a daily rollup
-- written in the same transaction (kept for AI_USAGE_DAILY_RETENTION_DAYS), the
-- running per-org monthly spend the budget check reads, and the optional
-- per-org monthly budget. Costs are USD micro-dollars (1e-6 USD).

CREATE TABLE ai_usage_events (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at    timestamptz NOT NULL DEFAULT now(),
    org_id        uuid REFERENCES organizations(id) ON DELETE SET NULL,
    user_id       uuid REFERENCES users(id) ON DELETE SET NULL,
    provider      text NOT NULL,
    model         text NOT NULL,
    feature       text NOT NULL,
    input_tokens  integer NOT NULL DEFAULT 0,
    output_tokens integer NOT NULL DEFAULT 0,
    cost_micros   bigint NOT NULL DEFAULT 0,
    latency_ms    integer NOT NULL DEFAULT 0,
    outcome       text NOT NULL CHECK (outcome IN ('ok', 'error', 'quota', 'budget'))
);

CREATE INDEX idx_ai_usage_events_created ON ai_usage_events (created_at);
CREATE INDEX idx_ai_usage_events_org ON ai_usage_events (org_id, created_at DESC) WHERE org_id IS NOT NULL;

-- org_id NULL = work with no tenant (background jobs without an org).
CREATE TABLE ai_usage_daily (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    day              date NOT NULL,
    org_id           uuid REFERENCES organizations(id) ON DELETE CASCADE,
    model            text NOT NULL,
    feature          text NOT NULL,
    calls            integer NOT NULL DEFAULT 0,
    failures         integer NOT NULL DEFAULT 0,
    quota_hits       integer NOT NULL DEFAULT 0,
    budget_hits      integer NOT NULL DEFAULT 0,
    input_tokens     bigint NOT NULL DEFAULT 0,
    output_tokens    bigint NOT NULL DEFAULT 0,
    cost_micros      bigint NOT NULL DEFAULT 0,
    latency_ms_total bigint NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX uq_ai_usage_daily ON ai_usage_daily
    (day, COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), model, feature);
CREATE INDEX idx_ai_usage_daily_org ON ai_usage_daily (org_id, day DESC) WHERE org_id IS NOT NULL;

CREATE TABLE ai_org_month_spend (
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    month       date NOT NULL,
    cost_micros bigint NOT NULL DEFAULT 0,
    calls       integer NOT NULL DEFAULT 0,
    PRIMARY KEY (org_id, month)
);

CREATE TABLE ai_org_budgets (
    org_id                uuid PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    monthly_budget_micros bigint NOT NULL CHECK (monthly_budget_micros > 0),
    updated_by            uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at            timestamptz NOT NULL DEFAULT now()
);
