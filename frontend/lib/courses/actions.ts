"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiUpload } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import type { AwardResult } from "@/lib/server/rewards";
import type { CertificateRule, FinalTestQuestion, NextTopic, SubmitFinalTestAttemptResult } from "@/lib/server/courses";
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
  disable_code_run?: boolean;
  disable_knowledge_check?: boolean;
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

// Folds an anonymous visitor's client-side-only progress (lib/courses/anon-progress.ts)
// into their real account, called once by <AnonProgressMigrator> right after
// login/register finds leftover localStorage progress for this course.
export async function migrateAnonProgressAction(
  courseID: string,
  input: { completed_module_ids: string[]; notes: Record<string, string>; reflections: Record<string, string> },
): Promise<ActionResult> {
  return apiAction("POST", `/api/courses/${courseID}/anon-progress/migrate`, input);
}

// Next suggestion after the ones already shown (`skip` = course ids), used by
// the card's "Show another" button.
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
  /** Learner's hide-knowledge-checks preference — lifts the server's completion gate for them. */
  skip_checks?: boolean;
}): Promise<ActionResult<ProgressResult>> {
  return apiAction<ProgressResult>("PATCH", `/api/modules/${input.moduleID}/progress`, {
    status: input.status,
    last_position_seconds: input.last_position_seconds ?? 0,
    skip_checks: input.skip_checks ?? false,
  });
}

/**
 * Saves a burst of ticks from the course overview: one PATCH per module, in the order the modules were touched,
 * stopping at the first refusal. Modules saved before it stay saved; the refreshed page shows what the server holds.
 */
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
  /** Present on a correct mcq attempt; the lesson body no longer ships it. */
  explanation?: string;
}

// Records one submit of an embedded lesson knowledge-check question. mcq
// answers are graded server-side (see backend RecordCheckAttempt) — the
// caller only sends the selection. sql questions have no server-side
// executor, so clientCorrect carries the client-graded (sql.js) result,
// same trust level the pre-existing sql-challenge segment already uses.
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
    description?: string;
    cover_url?: string;
    difficulty: string;
    tags: string[];
    is_free: boolean;
    disable_code_run: boolean;
    disable_knowledge_check: boolean;
  },
): Promise<ActionResult> {
  const body: Record<string, unknown> = {
    title: input.title,
    difficulty: input.difficulty,
    tags: input.tags,
    is_free: input.is_free,
    disable_code_run: input.disable_code_run,
    disable_knowledge_check: input.disable_knowledge_check,
    price_cents: 0,
  };
  if (input.description !== undefined) body.description = input.description;
  if (input.cover_url !== undefined && input.cover_url !== "") body.cover_url = input.cover_url;

  const result = await apiAction("PATCH", `/api/courses/${courseId}`, body);
  if (result.ok) {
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

// Toggles a lab module's per-placement Required flag (course_modules.lab_is_required,
// migration 044) — same lab can be required in one course and optional in another.
export async function updateModuleLabRequiredAction(moduleId: string, isRequired: boolean): Promise<ActionResult> {
  return apiAction("PATCH", `/api/modules/${moduleId}/lab-required`, { is_required: isRequired });
}

// Attaches (or, with null, detaches) the lab a notes lesson launches via its
// [[lab]] marker or right-rail hero (course_modules.lab_id).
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
    // Slug isn't known here — revalidate the dynamic route pattern itself
    // (Next.js resolves this to every matching /courses/{slug}/edit instance).
    revalidatePath("/courses/[slug]/edit", "page");
    revalidatePath(ROUTES.COURSES);
  }
  return result;
}

export async function uploadAssetAction(
  formData: FormData,
): Promise<ActionResult<{ url: string; storage_key: string }>> {
  return apiUpload<{ url: string; storage_key: string }>("/api/upload", formData);
}

// ─── Final test + certificates ───────────────────────────────────────────────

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
