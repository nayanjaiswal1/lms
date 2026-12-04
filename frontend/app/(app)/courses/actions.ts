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

export async function runSnippetAction(
  language: string,
  code: string,
): Promise<ActionResult<SnippetResult>> {
  return apiAction<SnippetResult>("POST", "/api/labs/run", { language, code });
}

function revalidateEnrollmentViews() {
  revalidatePath("/courses/[slug]", "page");
  revalidatePath(ROUTES.COURSES);
  revalidatePath(ROUTES.COURSES_ARCHIVED);
  revalidatePath(ROUTES.DASHBOARD);
  revalidatePath(ROUTES.LEARN);
}

export async function archiveCourseAction(courseId: string, archived: boolean): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/courses/${courseId}/archive`, { archived });
  if (result.ok) revalidateEnrollmentViews();
  return result;
}

export async function unenrollCourseAction(courseId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/courses/${courseId}/enrollment`);
  if (result.ok) revalidateEnrollmentViews();
  return result;
}
