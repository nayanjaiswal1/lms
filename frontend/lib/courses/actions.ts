"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiUpload } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import type { AwardResult } from "@/lib/server/rewards";
import type { LessonImportResult } from "@/lib/courses/lesson-import";
import type { CertificateRule, CourseAccessRules, CourseGeoRules, CourseSEO, FinalTestQuestion, NextTopic, SubmitFinalTestAttemptResult } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

interface ProgressResult {
  progress: unknown;
  rewards?: AwardResult;
}

export async function createCourseAction(input: {
  title:       string;
  description?: string;
  cover_url?:  string;
  difficulty?: string;
  tags?:       string[];
  is_free?:    boolean;
  price_cents?: number;
  disable_code_run?: boolean;
  disable_knowledge_check?: boolean;
  ppp_enabled?: boolean;
}): Promise<ActionResult<{ id: string; slug: string }>> {
  const result = await apiAction<{ id: string; slug: string }>("POST", "/api/courses", input);
  if (result.ok) revalidatePath(ROUTES.COURSES);
  return result;
}

export async function enrollAction(courseID: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/courses/${courseID}/enroll`);
  if (result.ok) revalidatePath(ROUTES.COURSES);
  return result;
}

export async function migrateAnonProgressAction(
  courseID: string,
  input: { completed_module_ids: string[]; notes: Record<string, string>; reflections: Record<string, string> },
): Promise<ActionResult> {
  return apiAction("POST", `/api/courses/${courseID}/anon-progress/migrate`, input);
}

export async function getNextTopicAction(skip: string[]): Promise<ActionResult<NextTopic>> {
  const query = skip.length ? `?skip=${encodeURIComponent(skip.join(","))}` : "";
  return apiAction<NextTopic>("GET", `/api/courses/next-topic${query}`);
}

export async function submitReviewAction(courseID: string, rating: number, comment = ""): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/courses/${courseID}/reviews`, { rating, comment });
  if (result.ok) revalidatePath(ROUTES.COURSES);
  return result;
}

export async function updateProgressAction(input: {
  moduleID: string;
  status: "not_started" | "in_progress" | "completed";
  last_position_seconds?: number;
  skip_checks?: boolean;
}): Promise<ActionResult<ProgressResult>> {
  return apiAction<ProgressResult>("PATCH", `/api/modules/${input.moduleID}/progress`, {
    status: input.status,
    last_position_seconds: input.last_position_seconds ?? 0,
    skip_checks: input.skip_checks ?? false,
  });
}

export async function saveCourseProgressAction(
  slug: string,
  changes: { moduleId: string; completed: boolean }[],
  skipChecks = false,
): Promise<ActionResult<{ rewards: AwardResult[] }>> {
  const rewards: AwardResult[] = [];
  for (const { moduleId, completed } of changes) {
    const result = await updateProgressAction({ moduleID: moduleId, status: completed ? "completed" : "in_progress", skip_checks: skipChecks });
    if (!result.ok) {
      revalidatePath(ROUTES.course(slug));
      return { ok: false, error: result.error ?? "Couldn't save your progress." };
    }
    if (completed && result.data?.rewards) rewards.push(result.data.rewards);
  }
  revalidatePath(ROUTES.course(slug));
  return { ok: true, data: { rewards } };
}

interface CheckAttemptResult {
  id: string;
  is_correct: boolean;
  explanation?: string;
}

export async function recordCheckAttemptAction(input: {
  moduleID: string;
  questionID: string;
  answer: Record<string, unknown>;
  clientCorrect?: boolean;
}): Promise<ActionResult<CheckAttemptResult>> {
  return apiAction<CheckAttemptResult>("POST", `/api/modules/${input.moduleID}/check-attempts`, {
    question_id: input.questionID,
    answer: input.answer,
    client_correct: input.clientCorrect ?? false,
  });
}

export async function saveLessonNoteAction(input: {
  moduleID: string;
  content: string;
}): Promise<ActionResult> {
  return apiAction("PUT", `/api/modules/${input.moduleID}/notes`, { content: input.content });
}

export async function deleteLessonNoteAction(moduleID: string): Promise<ActionResult> {
  return apiAction("DELETE", `/api/modules/${moduleID}/notes`);
}

export async function createModuleAction(input: {
  course_id: string;
  section_id: string;
  title: string;
  type: string;
  content_body?: string;
  estimated_minutes?: number;
}): Promise<ActionResult<{ id: string }>> {
  return apiAction<{ id: string }>("POST", `/api/sections/${input.section_id}/modules`, {
    title:             input.title,
    type:              input.type,
    content_body:      input.content_body,
    estimated_minutes: input.estimated_minutes,
  });
}

export async function updateCourseAction(
  courseId: string,
  slug: string,
  input: {
    title: string;
    description: string | null;
    cover_url: string | null;
    difficulty: string;
    tags: string[];
    is_free: boolean;
    price_cents: number;
    disable_code_run: boolean;
    disable_knowledge_check: boolean;
    ppp_enabled: boolean;
  },
): Promise<ActionResult<{ slug: string }>> {
  const body: Record<string, unknown> = {
    title: input.title,
    description: input.description,
    cover_url: input.cover_url,
    difficulty: input.difficulty,
    tags: input.tags,
    is_free: input.is_free,
    disable_code_run: input.disable_code_run,
    disable_knowledge_check: input.disable_knowledge_check,
    ppp_enabled: input.ppp_enabled,
    price_cents: input.price_cents,
  };

  const result = await apiAction<{ slug: string }>("PATCH", `/api/courses/${courseId}`, body);
  if (result.ok) {
    if (result.data && result.data.slug !== slug) revalidatePath(ROUTES.courseEdit(result.data.slug));
    revalidatePath(ROUTES.courseEdit(slug));
    revalidatePath(ROUTES.COURSES);
    revalidatePath(ROUTES.course(slug));
    revalidatePath(ROUTES.DASHBOARD);
  }
  return result;
}

export async function createSectionAction(input: {
  course_id: string;
  title:     string;
  position?: number;
}): Promise<ActionResult<{ id: string }>> {
  return apiAction<{ id: string }>("POST", `/api/courses/${input.course_id}/sections`, {
    title: input.title,
    position: input.position,
  });
}

export async function updateSectionAction(
  sectionId: string,
  input: { title: string },
): Promise<ActionResult> {
  return apiAction("PATCH", `/api/sections/${sectionId}`, { title: input.title });
}

export async function deleteSectionAction(sectionId: string): Promise<ActionResult> {
  return apiAction("DELETE", `/api/sections/${sectionId}`);
}

export async function reorderSectionsAction(
  courseId: string,
  sectionIds: string[],
): Promise<ActionResult> {
  return apiAction("PUT", `/api/courses/${courseId}/sections/order`, { section_ids: sectionIds });
}

export async function updateModuleAction(
  moduleId: string,
  input: {
    title: string;
    type: string;
    content_body?: string;
    estimated_minutes?: number;
    is_free_preview?: boolean;
  },
): Promise<ActionResult> {
  return apiAction("PATCH", `/api/modules/${moduleId}`, {
    title:              input.title,
    type:               input.type,
    content_body:       input.content_body,
    estimated_minutes:  input.estimated_minutes,
    is_free_preview:    input.is_free_preview ?? false,
  });
}

export async function updateModuleLabRequiredAction(moduleId: string, isRequired: boolean): Promise<ActionResult> {
  return apiAction("PATCH", `/api/modules/${moduleId}/lab-required`, { is_required: isRequired });
}

export async function setNotesModuleLabAction(moduleId: string, labId: string | null): Promise<ActionResult> {
  return apiAction("PUT", `/api/modules/${moduleId}/lab`, { lab_id: labId });
}

export async function deleteModuleAction(moduleId: string): Promise<ActionResult> {
  return apiAction("DELETE", `/api/modules/${moduleId}`);
}

export async function reorderModulesAction(
  sectionId: string,
  moduleIds: string[],
): Promise<ActionResult> {
  return apiAction("PUT", `/api/sections/${sectionId}/modules/order`, { module_ids: moduleIds });
}

export async function publishCourseAction(courseId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/courses/${courseId}/publish`);
  if (result.ok) {
    revalidatePath("/courses/[slug]/edit", "page");
    revalidatePath(ROUTES.COURSES);
  }
  return result;
}

export async function archiveCourseAction(courseId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/courses/${courseId}`);
  if (result.ok) revalidatePath("/", "layout");
  return result;
}

export async function restoreCourseAction(courseId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/courses/${courseId}/restore`);
  if (result.ok) revalidatePath("/", "layout");
  return result;
}

export async function uploadAssetAction(
  formData: FormData,
): Promise<ActionResult<{ url: string; storage_key: string }>> {
  return apiUpload<{ url: string; storage_key: string }>("/api/upload", formData);
}

export async function upsertFinalTestAction(
  courseId: string,
  input: {
    questions: FinalTestQuestion[];
    time_limit_minutes: number;
    passing_score_percent: number;
    max_attempts: number;
  },
): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/courses/${courseId}/final-test`, input);
  if (result.ok) revalidatePath("/courses/[slug]/edit", "page");
  return result;
}

export async function submitFinalTestAttemptAction(
  courseId: string,
  answers: Record<string, unknown>,
): Promise<ActionResult<SubmitFinalTestAttemptResult>> {
  return apiAction<SubmitFinalTestAttemptResult>(
    "POST",
    `/api/courses/${courseId}/final-test/attempt`,
    { answers },
  );
}

export async function upsertCertificateRuleAction(
  courseId: string,
  thresholdPercent: number,
): Promise<ActionResult<CertificateRule>> {
  const result = await apiAction<CertificateRule>(
    "PUT",
    `/api/courses/${courseId}/certificate-threshold`,
    { threshold_percent: thresholdPercent },
  );
  if (result.ok) revalidatePath("/courses/[slug]/edit", "page");
  return result;
}

export async function saveAccessRulesAction(
  courseID: string,
  rules: { prerequisites: string[]; modules: CourseAccessRules["modules"] },
): Promise<ActionResult<CourseAccessRules>> {
  return apiAction<CourseAccessRules>("PUT", `/api/courses/${courseID}/access-rules`, rules);
}

export async function saveCourseSEOAction(courseID: string, seo: CourseSEO): Promise<ActionResult<CourseSEO>> {
  return apiAction<CourseSEO>("PUT", `/api/courses/${courseID}/seo`, seo);
}

export async function importLessonsAction(
  courseID: string,
  input: { format: "csv" | "json"; content: string; dry_run: boolean },
): Promise<ActionResult<LessonImportResult>> {
  return apiAction<LessonImportResult>("POST", `/api/courses/${courseID}/lessons/import`, input);
}

export async function saveCourseGeoRulesAction(
  courseID: string,
  rules: CourseGeoRules,
): Promise<ActionResult<CourseGeoRules>> {
  return apiAction<CourseGeoRules>("PUT", `/api/courses/${courseID}/geo-rules`, rules);
}
