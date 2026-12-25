import "server-only";

import { apiGet } from "@/lib/server/api";

export interface FunnelCounts {
  enrolled: number;
  started: number;
  reached_25: number;
  reached_50: number;
  reached_75: number;
  completed: number;
}

export interface LessonStat {
  module_id: string;
  title: string;
  type: string;
  section_title: string;
  position: number;
  started: number;
  completed: number;
  completion_rate: number;
  drop_off: number;
}

export interface EnrollmentPoint {
  date: string;
  enrollments: number;
}

export interface CourseAnalytics {
  course_id: string;
  generated_at: string;
  funnel: FunnelCounts;
  lessons: LessonStat[];
  lessons_total: number;
  lessons_limit: number;
  lessons_offset: number;
  trend: EnrollmentPoint[];
}

interface Paged {
  total: number;
  limit: number;
  offset: number;
}

interface HardQuestion {
  assessment_question_id: string;
  question_id: string;
  title: string;
  type: string;
  module_id: string;
  module_title: string;
  answered: number;
  students: number;
  correct_rate: number;
}

export interface HardestQuestions extends Paged {
  questions: HardQuestion[];
}

interface LessonHelpfulness {
  module_id: string;
  title: string;
  helpful: number;
  not_helpful: number;
  helpful_pct: number | null;
  flagged: boolean;
  reasons: string[];
}

export interface LessonHelpfulnessPage extends Paged {
  lessons: LessonHelpfulness[];
  min_votes: number;
  flag_below_pct: number;
}

interface VideoDropOff {
  module_id: string;
  title: string;
  duration_seconds: number;
  viewers: number;
  avg_watched_seconds: number;
  reached: number[];
}

export interface VideoDropOffPage extends Paged {
  videos: VideoDropOff[];
}

interface CourseStudent {
  user_id: string;
  name: string;
  email: string;
  enrolled_at: string;
  completed_modules: number;
  total_modules: number;
  progress_pct: number;
  last_active_at: string | null;
  days_inactive: number | null;
  risk_reasons: string[];
}

export interface CourseStudents extends Paged {
  students: CourseStudent[];
}

interface OrgCourseSummary {
  course_id: string;
  title: string;
  slug: string;
  status: string;
  enrolled: number;
  completed: number;
  avg_progress_pct: number;
  active_last_7d: number;
  gross_cents: number;
  refunded_cents: number;
  net_cents: number;
  currency: string;
}

export interface OrgCourseSummaries extends Paged {
  courses: OrgCourseSummary[];
}

export interface StudentQuery {
  risk: "at_risk" | "all";
  inactiveDays: number;
  maxProgressPct: number;
  limit: number;
}

export function getCourseAnalytics(courseID: string, days: number, lessonsLimit: number): Promise<CourseAnalytics> {
  const params = new URLSearchParams({ days: String(days), lessons_limit: String(lessonsLimit) });
  return apiGet<CourseAnalytics>(`/api/courses/${courseID}/analytics?${params}`);
}

export function getHardestQuestions(courseID: string, limit: number): Promise<HardestQuestions> {
  const params = new URLSearchParams({ limit: String(limit) });
  return apiGet<HardestQuestions>(`/api/courses/${courseID}/analytics/questions?${params}`);
}

export function getLessonHelpfulness(courseID: string, limit: number): Promise<LessonHelpfulnessPage> {
  const params = new URLSearchParams({ limit: String(limit) });
  return apiGet<LessonHelpfulnessPage>(`/api/courses/${courseID}/analytics/lessons?${params}`);
}

export function getVideoDropOff(courseID: string, limit: number): Promise<VideoDropOffPage> {
  const params = new URLSearchParams({ limit: String(limit) });
  return apiGet<VideoDropOffPage>(`/api/courses/${courseID}/analytics/videos?${params}`);
}

export function getCourseStudents(courseID: string, q: StudentQuery): Promise<CourseStudents> {
  const params = new URLSearchParams({
    risk: q.risk,
    inactive_days: String(q.inactiveDays),
    max_progress_pct: String(q.maxProgressPct),
    limit: String(q.limit),
  });
  return apiGet<CourseStudents>(`/api/courses/${courseID}/analytics/students?${params}`);
}

export function getOrgCourseSummaries(limit: number, mine = false): Promise<OrgCourseSummaries> {
  const params = new URLSearchParams({ limit: String(limit) });
  if (mine) params.set("mine", "true");
  return apiGet<OrgCourseSummaries>(`/api/analytics/courses?${params}`);
}

export async function getOrgEnrollmentTrend(days: number): Promise<EnrollmentPoint[]> {
  const params = new URLSearchParams({ days: String(days) });
  const data = await apiGet<{ points: EnrollmentPoint[] }>(`/api/analytics/enrollment-trend?${params}`);
  return data.points ?? [];
}
