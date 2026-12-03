export const AI_USAGE_RANGE_OPTIONS = [
  { value: "7", label: "Last 7 days" },
  { value: "30", label: "Last 30 days" },
  { value: "90", label: "Last 90 days" },
  { value: "365", label: "Last 12 months" },
] as const;

export const AI_USAGE_DEFAULT_DAYS = "30";

/** Largest monthly budget the API accepts (USD). */
export const AI_BUDGET_MAX_USD = 1_000_000;

interface AiUsageTotals {
  calls: number;
  failures: number;
  quota_hits: number;
  budget_hits: number;
  input_tokens: number;
  output_tokens: number;
  /** USD micro-dollars (1e-6 USD), not paise. */
  cost_micros: number;
  avg_latency_ms: number;
}

interface AiUsageDay extends AiUsageTotals {
  day: string;
}

export interface AiUsageSlice extends AiUsageTotals {
  key: string;
  name: string;
}

/** `GET /api/admin/platform/ai-usage` */
export interface AiUsageReport {
  days: number;
  totals: AiUsageTotals;
  series: AiUsageDay[];
  by_model: AiUsageSlice[];
  by_feature: AiUsageSlice[];
}

/** `GET /api/admin/platform/ai-usage/orgs` row. */
export interface AiUsageOrg extends AiUsageTotals {
  org_id: string;
  org_name: string;
  /** Monthly budget in USD micro-dollars; null = no limit. */
  budget_micros: number | null;
  month_spent_micros: number;
}

/** Costs are USD micro-dollars: whole cents above $1, finer below so a cheap call is not shown as $0.00. */
export function formatUsd(micros: number): string {
  const usd = micros / 1_000_000;
  const digits = Math.abs(usd) >= 1 || usd === 0 ? 2 : 4;
  return new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", minimumFractionDigits: digits, maximumFractionDigits: digits }).format(usd);
}

export function formatCount(n: number): string {
  return new Intl.NumberFormat("en-US", { notation: n >= 100_000 ? "compact" : "standard" }).format(n);
}

/** Share of the monthly budget used, 0 when there is no budget. */
export function budgetUsedPct(org: Pick<AiUsageOrg, "budget_micros" | "month_spent_micros">): number {
  return org.budget_micros ? Math.round((org.month_spent_micros / org.budget_micros) * 100) : 0;
}
