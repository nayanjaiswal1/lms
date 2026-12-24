"use server";

import type { Assessment, AssessmentResult } from "@/lib/assessments/types";
import { OFFSET_PAGE_SIZE, offsetPage, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { ProctoringConfig } from "@/lib/assessments/types";

interface CreateAssessmentInput {
  title: string;
  description?: string;
  parent_type: string;
  duration_minutes: number;
  pass_percentage: number;
  max_attempts: number;
  shuffle_questions: boolean;
  shuffle_options: boolean;
  allow_backtrack: boolean;
  show_results: boolean;
  proctoring: ProctoringConfig;
}

interface CreateAssessmentResult {
  ok?: boolean;
  error?: string;
  id?: string;
}

export async function createAssessmentAction(input: CreateAssessmentInput): Promise<CreateAssessmentResult> {
  const result = await apiAction<{ id: string }>("POST", "/api/assessments", input);
  if (!result.ok) return { error: result.error };
  revalidatePath(ROUTES.ASSESSMENTS);
  return { ok: true, id: result.data?.id };
}

interface UpdateAssessmentInput extends CreateAssessmentInput {
  parent_id?: string | null;
}

export async function updateAssessmentAction(assessmentId: string, input: UpdateAssessmentInput): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/assessments/${assessmentId}`, input);
  if (result.ok) revalidatePath(ROUTES.assessmentEdit(assessmentId));
  return result;
}

export async function addAssessmentQuestionAction(assessmentId: string, questionId: string, points?: number): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/assessments/${assessmentId}/questions`, { question_id: questionId, points });
  if (result.ok) revalidatePath(ROUTES.assessmentEdit(assessmentId));
  return result;
}

export async function removeAssessmentQuestionAction(assessmentId: string, aqId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/assessments/${assessmentId}/questions/${aqId}`);
  if (result.ok) revalidatePath(ROUTES.assessmentEdit(assessmentId));
  return result;
}

export async function publishAssessmentAction(assessmentId: string): Promise<ActionResult> {
  return setAssessmentStatusAction(assessmentId, "published");
}

export async function setAssessmentStatusAction(assessmentId: string, status: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/assessments/${assessmentId}/status`, { status });
  if (result.ok) {
    revalidatePath(ROUTES.assessmentEdit(assessmentId));
    revalidatePath(ROUTES.ASSESSMENTS);
  }
  return result;
}

export async function assignAssessmentAction(
  assessmentId: string,
  assigneeType: "student" | "group",
  assigneeIds: string[],
): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/assessments/${assessmentId}/assignments`, {
    assignee_type: assigneeType,
    assignee_ids: assigneeIds,
  });
  if (result.ok) {
    revalidatePath(ROUTES.assessmentEdit(assessmentId));
    revalidatePath(ROUTES.ASSESSMENTS);
  }
  return result;
}

export async function loadMoreAssessmentsAction(search: string, cursor: string): Promise<ActionResult<Page<Assessment>>> {
  const params = new URLSearchParams({ limit: String(OFFSET_PAGE_SIZE), offset: cursor });
  if (search) params.set("search", search);
  const res = await apiAction<{ assessments: Assessment[] }>("GET", `/api/assessments?${params}`);
  if (!res.ok || !res.data) return { error: res.error };
  return { ok: true, data: offsetPage(res.data.assessments, Number(cursor)) };
}

export async function loadMoreResultsAction(cursor: string): Promise<ActionResult<Page<AssessmentResult>>> {
  return apiActionPage<AssessmentResult>("/api/my/assessment-results", cursor);
}
