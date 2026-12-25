"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import ROUTES from "@/lib/routes";
import { discussionQuery, type DiscussionFilter, type DiscussionReply, type DiscussionThread } from "./types";

export async function loadMoreDiscussionsAction(
  courseId: string,
  filter: DiscussionFilter,
  cursor: string,
): Promise<ActionResult<Page<DiscussionThread>>> {
  return apiActionPage<DiscussionThread>(`/api/courses/${courseId}/discussions${discussionQuery(filter)}`, cursor);
}

export async function loadMoreRepliesAction(id: string, cursor: string): Promise<ActionResult<Page<DiscussionReply>>> {
  return apiActionPage<DiscussionReply>(`/api/discussions/${id}/replies`, cursor);
}

export async function createDiscussionAction(
  slug: string,
  courseId: string,
  input: { title: string; body: string; tags: string[]; module_id: string | null },
): Promise<ActionResult<{ id: string }>> {
  const result = await apiAction<{ id: string }>("POST", `/api/courses/${courseId}/discussions`, input);
  if (result.ok) revalidatePath(ROUTES.courseDiscussions(slug));
  return result;
}

async function mutate(slug: string, id: string, method: "POST" | "PUT" | "PATCH" | "DELETE", path: string, body?: unknown): Promise<ActionResult> {
  const result = await apiAction(method, `/api/discussions/${id}${path}`, body);
  if (result.ok) revalidatePath(ROUTES.courseDiscussion(slug, id));
  return result;
}

export async function replyAction(slug: string, id: string, body: string): Promise<ActionResult> {
  return mutate(slug, id, "POST", "/replies", { body });
}

export async function voteAction(id: string, targetId: string, value: number): Promise<ActionResult> {
  return apiAction("PUT", `/api/discussions/${id}/vote`, { target_id: targetId, value });
}

export async function acceptAction(slug: string, id: string, replyId: string | null): Promise<ActionResult> {
  return mutate(slug, id, "PUT", "/accepted", { reply_id: replyId });
}

export async function subscribeAction(slug: string, id: string, subscribed: boolean): Promise<ActionResult> {
  return mutate(slug, id, "PUT", "/subscription", { subscribed });
}

export async function setFlagsAction(
  slug: string,
  id: string,
  flags: { is_pinned?: boolean; is_locked?: boolean },
): Promise<ActionResult> {
  return mutate(slug, id, "PATCH", "", flags);
}

export async function deleteReplyAction(slug: string, id: string, replyId: string): Promise<ActionResult> {
  return mutate(slug, id, "DELETE", `/replies/${replyId}`);
}

export async function deleteDiscussionAction(slug: string, id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/discussions/${id}`);
  if (result.ok) revalidatePath(ROUTES.courseDiscussions(slug));
  return result;
}
