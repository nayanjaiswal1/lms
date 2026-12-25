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

export interface DayStat {
  day: string;
  active_learners: number;
  lessons_completed: number;
  quizzes_submitted: number;
}

export interface CourseRevenue {
  course_id: string;
  course: string;
  instructor: string;
  currency: string;
  sales: number;
  gross_cents: number;
  refund_cents: number;
  net_cents: number;
  refunds: number;
  share_cents: number;
  paid_cents: number;
  paying_cents: number;
  unpaid_cents: number;
}

export interface Engagement {
  days: DayStat[];
  monthly_active: number;
  previous_active: number;
  churned: number;
  cohorts: { month: string; learners: number; retained: number[] }[];
  revenue: CourseRevenue[];
}

export interface Performance {
  courses: { course_id: string; title: string; enrolled: number; completed: number }[];
  questions: { question_id: string; title: string; tried: number; solved: number }[];
}

export const TREND_DAYS = [30, 90, 365] as const;

export function trendDays(raw: string | undefined): number {
  return TREND_DAYS.find((d) => String(d) === raw) ?? TREND_DAYS[0];
}

interface SkillPoint {
  month: string;
  answers: number;
  correct: number;
}

interface SkillProgress {
  skill: string;
  learners: number;
  answers: number;
  correct: number;
  change_points: number | null;
  points: SkillPoint[];
}

export interface SkillPage {
  learner?: string;
  items: SkillProgress[];
  next_cursor?: string;
}

export const SKILL_MONTHS = [3, 6, 12] as const;

export function skillMonths(raw: string | null | undefined): number {
  return SKILL_MONTHS.find((m) => String(m) === raw) ?? 6;
}

export interface SkillFilters {
  months?: string;
  group_id?: string;
  user_id?: string;
  cursor?: string;
}

interface ReportOption {
  id: string;
  label: string;
}

export interface ReportOptions {
  groups: ReportOption[];
  courses: ReportOption[];
}

export interface ReportFilters {
  group_id?: string;
  course_id?: string;
  from?: string;
  to?: string;
  cursor?: string;
}

export function reportQuery(filters: ReportFilters | SkillFilters): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(filters)) if (v) q.set(k, v);
  const s = q.toString();
  return s ? `?${s}` : "";
}

export function formatMinutes(seconds: number): string {
  const m = Math.floor(seconds / 60);
  return m >= 60 ? `${Math.floor(m / 60)}h ${String(m % 60).padStart(2, "0")}m` : `${m}m`;
}

export function funnelPercent(count: number, enrolled: number): number {
  return enrolled > 0 ? Math.round((count / enrolled) * 100) : 0;
}
