"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { AdmissionForm, AttendanceStatus, Grading, HomeworkInput } from "./types";

async function write<T = undefined>(refresh: string, method: "POST" | "PUT" | "PATCH" | "DELETE", path: string, body?: unknown): Promise<ActionResult<T>> {
  const result = await apiAction<T>(method, path, body);
  if (result.ok) revalidatePath(refresh, "layout");
  return result;
}

const homeworkPath = (groupId: string, id: string) => `/api/groups/${groupId}/homework/${id}`;

export async function saveHomeworkAction(groupId: string, id: string | null, input: HomeworkInput): Promise<ActionResult<{ id: string }>> {
  return write<{ id: string }>(ROUTES.group(groupId), id ? "PUT" : "POST", id ? homeworkPath(groupId, id) : `/api/groups/${groupId}/homework`, input);
}

export async function deleteHomeworkAction(groupId: string, id: string): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "DELETE", homeworkPath(groupId, id));
}

export async function submitHomeworkAction(groupId: string, id: string, input: { body: string; link_url: string }): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `${homeworkPath(groupId, id)}/submission`, input);
}

export async function requestShowcaseAction(groupId: string, id: string, on: boolean): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `${homeworkPath(groupId, id)}/submission/showcase`, { on });
}

export async function approveShowcaseAction(groupId: string, id: string, submissionId: string, on: boolean): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `${homeworkPath(groupId, id)}/submissions/${submissionId}/showcase`, { on });
}

export async function gradeSubmissionAction(groupId: string, id: string, submissionId: string, input: { score: number; feedback: string }): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `${homeworkPath(groupId, id)}/submissions/${submissionId}/grade`, input);
}

export async function allocateReviewsAction(groupId: string, id: string): Promise<ActionResult<{ added: number; short: number }>> {
  return write<{ added: number; short: number }>(ROUTES.group(groupId), "POST", `${homeworkPath(groupId, id)}/peer-reviews`);
}

export async function saveReviewAction(groupId: string, id: string, reviewId: string, input: { rating: number; feedback: string }): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `${homeworkPath(groupId, id)}/peer-reviews/${reviewId}`, input);
}

export async function markHelpfulAction(groupId: string, id: string, reviewId: string, on: boolean): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `${homeworkPath(groupId, id)}/peer-reviews/${reviewId}/helpful`, { on });
}

export async function saveGradingAction(groupId: string, input: Grading): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `/api/groups/${groupId}/grading`, input);
}

export async function markAttendanceAction(groupId: string, sessionId: string, marks: { user_id: string; status: AttendanceStatus | null }[]): Promise<ActionResult> {
  return write(ROUTES.session(sessionId), "PUT", `/api/groups/${groupId}/sessions/${sessionId}/attendance`, { marks });
}

export async function checkInAction(groupId: string, sessionId: string, leaving: boolean): Promise<ActionResult> {
  return write(ROUTES.session(sessionId), "POST", `/api/groups/${groupId}/sessions/${sessionId}/check-in`, { leaving });
}

export async function saveAdmissionFormAction(groupId: string, form: AdmissionForm): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `/api/groups/${groupId}/admissions`, form);
}

export async function scoreApplicationAction(groupId: string, id: string, points: Record<string, number>): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `/api/groups/${groupId}/applications/${id}/points`, { points });
}

export async function decideApplicationAction(groupId: string, id: string, input: { status: string; note: string }): Promise<ActionResult> {
  return write(ROUTES.group(groupId), "PUT", `/api/groups/${groupId}/applications/${id}/decision`, input);
}

export async function applyAction(groupId: string, input: { motivation: string; answers: Record<string, string> }): Promise<ActionResult> {
  return write(ROUTES.ADMISSIONS, "POST", `/api/admissions/${groupId}`, input);
}

export async function withdrawApplicationAction(groupId: string): Promise<ActionResult> {
  return write(ROUTES.ADMISSIONS, "DELETE", `/api/admissions/${groupId}`);
}

export async function addActionItemAction(sessionId: string, input: { owner_id: string; description: string; due_on: string }): Promise<ActionResult> {
  return write(ROUTES.session(sessionId), "POST", `/api/mentor-sessions/${sessionId}/action-items`, input);
}

export async function setActionItemStatusAction(id: string, status: "open" | "done" | "dropped"): Promise<ActionResult> {
  const result = await write(ROUTES.DASHBOARD, "PATCH", `/api/action-items/${id}`, { status });
  if (result.ok) revalidatePath("/sessions/[sessionId]", "page");
  return result;
}
