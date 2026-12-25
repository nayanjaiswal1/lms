import "server-only";

import { apiGet, apiGetPage } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { discussionQuery, type DiscussionFilter, type DiscussionReply, type DiscussionThread } from "./types";

export function getDiscussions(courseId: string, filter: DiscussionFilter): Promise<Page<DiscussionThread>> {
  return apiGetPage<DiscussionThread>(`/api/courses/${courseId}/discussions${discussionQuery(filter)}`);
}

export function getPinnedDiscussions(courseId: string, filter: DiscussionFilter): Promise<Page<DiscussionThread>> {
  return apiGetPage<DiscussionThread>(`/api/courses/${courseId}/discussions${discussionQuery(filter, { pinned: "true" })}`);
}

export function getDiscussion(id: string): Promise<{ thread: DiscussionThread; can_moderate: boolean }> {
  return apiGet(`/api/discussions/${id}`);
}

export function getDiscussionReplies(id: string): Promise<Page<DiscussionReply>> {
  return apiGetPage<DiscussionReply>(`/api/discussions/${id}/replies`);
}
