export interface LearnerRow {
  user_id: string;
  name: string;
  email: string;
  groups: string[];
  enrolled_courses: number;
  percent_complete: number;
  last_active_at: string | null;
  best_score_percent: number | null;
  assessment_seconds: number;
}

interface FunnelModule {
  module_id: string;
  title: string;
  completed: number;
}

export interface CourseFunnel {
  course_id: string;
  title: string;
  enrolled: number;
  started: number;
  completed: number;
  modules: FunnelModule[];
}

export interface ReportOption {
  id: string;
  label: string;
}

export interface ReportOptions {
  groups: ReportOption[];
  courses: ReportOption[];
}

/** The report filters, as the page's search params carry them. */
export interface ReportFilters {
  group_id?: string;
  course_id?: string;
  from?: string;
  to?: string;
  cursor?: string;
}

/** Query string (with leading "?", or "") of the filters that are set. */
export function reportQuery(filters: ReportFilters): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(filters)) if (v) q.set(k, v);
  const s = q.toString();
  return s ? `?${s}` : "";
}

/** "1h 05m" / "12m"; assessment time is stored in seconds. */
export function formatMinutes(seconds: number): string {
  const m = Math.floor(seconds / 60);
  return m >= 60 ? `${Math.floor(m / 60)}h ${String(m % 60).padStart(2, "0")}m` : `${m}m`;
}

/** Share of `enrolled` that reached a funnel stage, 0 when nobody is enrolled. */
export function funnelPercent(count: number, enrolled: number): number {
  return enrolled > 0 ? Math.round((count / enrolled) * 100) : 0;
}
