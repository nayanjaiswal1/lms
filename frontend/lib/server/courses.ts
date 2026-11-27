import "server-only";

import { apiAction, apiGet, apiGetPublic, apiPost } from "@/lib/server/api";
import type { BundleRef } from "@/lib/server/bundles";
import { fetchAllPages } from "@/lib/pagination";

export interface InstructorPreview {
  avatar_url: string | null;
  headline: string | null;
  bio: string | null;
  profile_slug: string | null;
  course_count: number;
}

export interface Course {
  id: string;
  org_id: string;
  creator_id: string;
  title: string;
  slug: string;
  description: string | null;
  cover_url: string | null;
  difficulty: string;
  tags: string[];
  status: string;
  forked_from_id: string | null;
  price_cents: number;
  is_free: boolean;
  is_public: boolean;
  estimated_hours: number | null;
  /** Days the course runs or takes; null = self-paced. */
  duration_days: number | null;
  instructor_name: string;
  instructor?: InstructorPreview;
  avg_rating: number | null;
  review_count: number;
  enrollment_count?: number;
  disable_code_run: boolean;
  disable_knowledge_check: boolean;
  created_at: string;
  updated_at: string;
}

export interface CourseModule {
  id: string;
  course_id: string;
  section_id: string;
  title: string;
  type: string;
  position: number;
  is_free_preview: boolean;
  storage_key: string | null;
  duration_seconds: number | null;
  content_body: string | null;
  assessment_id: string | null;
  estimated_minutes: number | null;
  /** The practice problems of a type "coding" module. */
  problems?: { id: string; title: string; difficulty: string }[];
  // Course library (migration 044) — see docs/courses.md "Course library".
  lab_id?: string | null;
  lab_is_required?: boolean;
  /** Embedded lesson questions; a module that has any completes only once they are answered. */
  knowledge_check?: unknown[];
  copied_from_module_id?: string | null;
  // Set by the API on enforce_sequential courses until earlier modules are complete.
  locked?: boolean;
}

export interface CourseSection {
  id: string;
  course_id: string;
  title: string;
  position: number;
  group_title: string | null;
  modules: CourseModule[];
}

export interface CourseTree extends Course {
  sections: CourseSection[];
}

// EnrollmentProgress is the enrolled course's completion snapshot, embedded
// directly in each Enrollment by GET /api/enrollments/me — no per-course
// getCourseProgress call needed to render enrolled-course cards.
// last_activity_at is the most recent module touched, or null when the
// student hasn't started any module yet (fall back to enrolled_at).
export interface EnrollmentProgress {
  completed: number;
  total: number;
  pct: number;
  last_activity_at: string | null;
}

export interface Enrollment {
  id: string;
  user_id: string;
  course_id: string;
  enrolled_at: string;
  completed_at: string | null;
  archived_at: string | null;
  course: Course;
  progress: EnrollmentProgress;
}

export interface ModuleProgress {
  module_id: string;
  status: "not_started" | "in_progress" | "completed";
  last_position_seconds: number;
  completed_at: string | null;
  updated_at: string;
}

interface CourseProgressSummary {
  completed: number;
  total: number;
  pct: number;
  modules: ModuleProgress[];
}

// Anonymous marketplace catalog for the public landing page. Never throws —
// the landing page must still render when the backend is unreachable.
export async function getPublicCourses(
  limit = 12,
): Promise<{ courses: Course[]; total: number }> {
  try {
    const data = await apiGetPublic<{ courses?: Course[] | null; total?: number }>(
      `/api/public/courses?limit=${limit}`,
      { revalidate: 60 },
    );
    return { courses: data?.courses ?? [], total: data?.total ?? 0 };
  } catch {
    return { courses: [], total: 0 };
  }
}

// Anonymous course-learning flow (docs/anonymous.md) — returns a tree only
// for a published, is_public course; never throws, mirroring getPublicCourses,
// since a missing backend and "not a public course" both just mean the page
// below renders notFound().
export async function getPublicCourseTree(slug: string): Promise<CourseTree | null> {
  try {
    return await apiGetPublic<CourseTree>(`/api/public/courses/${slug}/tree`, { revalidate: 60 });
  } catch {
    return null;
  }
}

// Language versions of one lesson's body (module_translations, migration 049).
// Both readers swallow errors: a lesson with no translations and a backend
// hiccup look the same to the page — no language switcher, original body.
export interface ModuleTranslation {
  module_id: string;
  locale: string;
  content_body: string;
  updated_at: string;
}

export async function getModuleTranslations(moduleId: string): Promise<ModuleTranslation[]> {
  try {
    const data = await apiGet<{ translations: ModuleTranslation[] }>(`/api/modules/${moduleId}/translations`);
    return data.translations ?? [];
  } catch {
    return [];
  }
}

export async function getPublicModuleTranslations(slug: string, moduleId: string): Promise<ModuleTranslation[]> {
  try {
    const data = await apiGetPublic<{ translations: ModuleTranslation[] }>(
      `/api/public/courses/${slug}/modules/${moduleId}/translations`,
      { revalidate: 60 },
    );
    return data.translations ?? [];
  } catch {
    return [];
  }
}

export async function getCourses(query = ""): Promise<Course[]> {
  const data = await apiGet<{ courses: Course[] }>(`/api/courses${query}`);
  return data.courses ?? [];
}

export async function getCourseTree(courseID: string): Promise<CourseTree> {
  return apiGet<CourseTree>(`/api/courses/${courseID}`);
}

export interface CourseDetailForViewer extends CourseTree {
  enforce_sequential?: boolean;
  is_enrolled: boolean;
  progress: CourseProgressSummary | null;
  my_rating: number | null;
  my_comment: string;
  bundles: BundleRef[]; // published bundles this course is part of
}

// Resolves a course by its URL slug for the current viewer in a single call
// — enrollment status, progress, and star rating are folded into the
// response server-side, instead of fetching the whole catalog + full
// enrollment list just to find one course by slug, plus separate per-course
// round trips for viewer-specific data.
export async function getCourseDetailBySlug(slug: string): Promise<CourseDetailForViewer> {
  return apiGet<CourseDetailForViewer>(`/api/courses/by-slug/${slug}`);
}

// Active enrollments by default; `archived: true` returns only the archived ones.
export function getEnrollments(options: { archived?: boolean } = {}): Promise<Enrollment[]> {
  return fetchAllPages<Enrollment>(apiGet, `/api/enrollments/me${options.archived ? "?archived=true" : ""}`);
}

export type NextTopicReason = "continue" | "start" | "interest" | "level";

export interface NextTopic {
  course: Course;
  reason: NextTopicReason;
  progress: EnrollmentProgress | null;
}

// "What to learn next" card: the course picked by rule (unfinished course
// first, else best fit for the student's interests and level). Returns null
// (not thrown) when there is nothing to suggest, a normal empty state.
export async function getNextTopic(): Promise<NextTopic | null> {
  try {
    return await apiGet<NextTopic>("/api/courses/next-topic");
  } catch {
    return null;
  }
}

// `getCourses()` only returns the published catalog — an enrolled course
// that's since been unpublished/archived won't appear there, only in
// `getEnrollments()`. Callers resolving a course by slug must check both.
export function findCourseBySlug(courses: Course[], enrollments: Enrollment[], slug: string): Course | undefined {
  return courses.find((c) => c.slug === slug) ?? enrollments.find((e) => e.course.slug === slug)?.course;
}

// Resolves the /courses/{slug}/edit* routes' slug param to a course, scoped
// to courses the caller instructs (role=instructor already covers drafts,
// unlike the plain published-only getCourses() the public catalog uses).
export async function getInstructorCourseBySlug(slug: string): Promise<Course | undefined> {
  const ownCourses = await getCourses("?role=instructor");
  return ownCourses.find((c) => c.slug === slug);
}

export async function getCourseProgress(courseID: string): Promise<CourseProgressSummary> {
  return apiGet<CourseProgressSummary>(`/api/courses/${courseID}/progress/me`);
}

export async function getMyCheckProgress(moduleID: string): Promise<string[]> {
  const data = await apiGet<{ passed_question_ids: string[] }>(`/api/modules/${moduleID}/check-attempts/me`);
  return data.passed_question_ids ?? [];
}

export async function getMyLessonNote(moduleID: string): Promise<string | null> {
  const data = await apiGet<{ content: string | null }>(`/api/modules/${moduleID}/notes/me`);
  return data.content;
}


export interface StudentProgressRow {
  user_id: string;
  name: string;
  email: string;
  completed: number;
  total: number;
  pct: number;
}

export async function getAllStudentProgress(courseID: string): Promise<StudentProgressRow[]> {
  const data = await apiGet<{ progress: StudentProgressRow[] }>(`/api/courses/${courseID}/progress`);
  return data.progress ?? [];
}

// ─── Final test + certificates ───────────────────────────────────────────────

interface MCQOption {
  id: string;
  text: string;
  is_correct?: boolean;
}

interface MCQContent {
  prompt: string;
  multiple: boolean;
  options: MCQOption[];
  explanation?: string;
}

interface TestCase {
  id: string;
  stdin: string;
  expected: string;
  hidden: boolean;
  weight: number;
}

interface CodingContent {
  prompt: string;
  languages: string[];
  starter_code: Record<string, string>;
  time_limit_ms: number;
  memory_limit_kb: number;
  test_cases: TestCase[];
}

export interface FinalTestQuestion {
  id: string;
  type: "mcq" | "coding";
  points: number;
  mcq?: MCQContent;
  coding?: CodingContent;
}

export interface StudentFinalTest {
  id: string;
  course_id: string;
  questions: FinalTestQuestion[];
  time_limit_minutes: number;
  passing_score_percent: number;
  max_attempts: number;
  attempts_used: number;
  already_passed: boolean;
  cert_uuid?: string;
}

interface FinalTestAttempt {
  id: string;
  user_id: string;
  final_test_id: string;
  score: number;
  total: number;
  passed: boolean;
  completed_at: string;
}

type CertificateIssueType = "final_test" | "manual" | "threshold";

export interface Certificate {
  id: string;
  user_id: string;
  course_id: string;
  final_test_attempt_id: string | null;
  issued_at: string;
  cert_uuid: string;
  issue_type: CertificateIssueType;
  issued_by: string | null;
}


export interface CertificateRule {
  // null when the instructor has not configured a threshold yet.
  threshold_percent: number | null;
}

export interface SubmitFinalTestAttemptResult {
  attempt: FinalTestAttempt;
  certificate?: Certificate;
}

// Returns null when the course has no final test, or the learner hasn't
// completed every module yet — both are expected states, not errors, so the
// course page can decide what CTA (if any) to show.
export async function getFinalTest(courseID: string): Promise<StudentFinalTest | null> {
  try {
    return await apiGet<StudentFinalTest>(`/api/courses/${courseID}/final-test`);
  } catch {
    return null;
  }
}

export interface FinalTestConfig {
  id: string;
  course_id: string;
  questions: FinalTestQuestion[];
  time_limit_minutes: number;
  passing_score_percent: number;
  max_attempts: number;
}

// For instructors the final-test resource includes correct answers (the
// authoring form). Null when the course has no final test yet.
export async function getFinalTestForEdit(courseID: string): Promise<FinalTestConfig | null> {
  const res = await apiAction<FinalTestConfig>("GET", `/api/courses/${courseID}/final-test`);
  if (res.status === 404) return null;
  if (!res.ok || !res.data) throw new Error(res.error ?? "Could not load the final test.");
  return res.data;
}


// The caller's own certificate for one course, if any — scoped to (user,
// course) rather than fetching every certificate the learner has ever earned
// and filtering client-side. Never throws: no certificate yet is a normal
// state, not an error the course page should crash on.
export async function getMyCertificateForCourse(courseID: string): Promise<Certificate | null> {
  try {
    return await apiGet<Certificate | null>(`/api/courses/${courseID}/certificates/me`);
  } catch {
    return null;
  }
}

// Instructor-only — threshold_percent is null when the course has no
// threshold configured yet (a normal, not-yet-set-up state).
export async function getCertificateRule(courseID: string): Promise<CertificateRule | null> {
  try {
    return await apiGet<CertificateRule>(`/api/courses/${courseID}/certificate-threshold`);
  } catch {
    return null;
  }
}

// Evaluates and, if eligible, issues the caller's own threshold-based
// certificate for this course. Safe to call on every course-page render —
// a no-op once a certificate already exists or no rule is configured.
// Never throws: an unreachable backend just means no certificate this load.
export async function checkThresholdCertificate(courseID: string): Promise<Certificate | null> {
  try {
    return await apiPost<Certificate | null>(`/api/courses/${courseID}/certificates`);
  } catch {
    return null;
  }
}

/** Labs a course author may attach to a notes lesson (own org + platform library), first page only. */
export async function getAttachableLabOptions(): Promise<{ label: string; value: string }[]> {
  const page = await apiGet<{ items: { id: string; title: string }[] }>("/api/library?type=lab").catch(() => null);
  return (page?.items ?? []).map((i) => ({ label: i.title, value: i.id }));
}
