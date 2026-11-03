"use server";

import { apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@/lib/pagination";
import type { MentorConversation } from "@/lib/server/mentoring";

export async function loadMoreConversationsAction(cursor: string): Promise<ActionResult<Page<MentorConversation>>> {
  return apiActionPage<MentorConversation>("/api/mentor-conversations", cursor);
}
