interface UsageStanding {
  key: string;
  used: number;
  limit: number | null;
}

export interface OrgUsage {
  tier_id: string;
  tier_name: string;
  usage: UsageStanding[];
}

const USAGE_WARN_PERCENT = 80;

export const USAGE_LABELS: Record<string, string> = {
  storage_bytes: "Course file storage",
};

export function usagePercent(s: UsageStanding): number {
  if (s.limit === null || s.limit <= 0) return s.limit === 0 ? 100 : 0;
  return Math.min(100, Math.floor((s.used / s.limit) * 100));
}

export function nearLimit(usage: UsageStanding[]): UsageStanding[] {
  return usage
    .filter((s) => s.limit !== null && usagePercent(s) >= USAGE_WARN_PERCENT)
    .sort((a, b) => usagePercent(b) - usagePercent(a));
}
