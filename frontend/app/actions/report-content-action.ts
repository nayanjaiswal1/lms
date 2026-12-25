"use server";

import type { ReportableContent } from "@/lib/moderation/reportable";
import { apiAction, type ActionResult } from "@/lib/server/api";

export async function reportContentAction(
  contentType: ReportableContent,
  contentId: string,
  reason: string,
  description: string,
): Promise<ActionResult> {
  return apiAction("POST", "/api/content-reports", {
    content_type: contentType,
    content_id: contentId,
    reason,
    description,
  });
}
