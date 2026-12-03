interface UsageStanding {
  key: string;
  used: number;
  /** null = unlimited */
  limit: number | null;
}

export interface OrgUsage {
  tier_id: string;
  tier_name: string;
  usage: UsageStanding[];
}

/** Share of the plan limit at which the upgrade banner appears. */
const USAGE_WARN_PERCENT = 80;

export const USAGE_LABELS: Record<string, string> = {
  storage_bytes: "Course file storage",
};

/** Whole-number percent of the limit used, capped at 100; 0 when unlimited. */
export function usagePercent(s: UsageStanding): number {
  if (s.limit === null || s.limit <= 0) return s.limit === 0 ? 100 : 0;
  return Math.min(100, Math.floor((s.used / s.limit) * 100));
}

/** The standings at or over the warning threshold, fullest first. */
export function nearLimit(usage: UsageStanding[]): UsageStanding[] {
  return usage
    .filter((s) => s.limit !== null && usagePercent(s) >= USAGE_WARN_PERCENT)
    .sort((a, b) => usagePercent(b) - usagePercent(a));
}
