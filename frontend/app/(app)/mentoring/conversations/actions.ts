"use server";

import { apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { DirectMessage, MentorConversation } from "@/lib/server/mentoring";

export async function loadMoreConversationsAction(cursor: string): Promise<ActionResult<Page<MentorConversation>>> {
  return apiActionPage<MentorConversation>("/api/mentor-conversations", cursor);
}

export async function loadOlderMessagesAction(
  conversationId: string,
  cursor: string,
): Promise<ActionResult<Page<DirectMessage>>> {
  return apiActionPage<DirectMessage>(`/api/mentor-conversations/${encodeURIComponent(conversationId)}/messages`, cursor);
}
