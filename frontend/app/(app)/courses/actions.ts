"use server";
import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

export interface SnippetResult {
  exit_ok: boolean;
  stdout: string;
  stderr: string;
}

// Runs a standalone lesson code snippet through the backend Piston executor.
// No lab session involved — see POST /api/labs/run.
export async function runSnippetAction(
  language: string,
  code: string,
): Promise<ActionResult<SnippetResult>> {
  return apiAction<SnippetResult>("POST", "/api/labs/run", { language, code });
}

// Enrollment changes show on the course page, My Courses, the dashboard and Learn hub.
function revalidateEnrollmentViews() {
  revalidatePath("/courses/[slug]", "page");
  revalidatePath(ROUTES.COURSES);
  revalidatePath(ROUTES.COURSES_ARCHIVED);
  revalidatePath(ROUTES.DASHBOARD);
  revalidatePath(ROUTES.LEARN);
}

// Hides (or restores) an enrolled course from My Courses; access and progress stay.
export async function archiveCourseAction(courseId: string, archived: boolean): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/courses/${courseId}/archive`, { archived });
  if (result.ok) revalidateEnrollmentViews();
  return result;
}

// Leaves a free course and deletes the learner's progress; the server rejects paid courses with 409.
export async function unenrollCourseAction(courseId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/courses/${courseId}/enrollment`);
  if (result.ok) revalidateEnrollmentViews();
  return result;
}
