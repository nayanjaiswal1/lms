"use server";

import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import type { FeedbackSubjectType } from "@/lib/server/feedback";

export async function submitFeedbackAction(input: {
  subjectType: FeedbackSubjectType;
  subjectId: string;
  rating?: number;
  comment?: string;
  skip?: boolean;
}): Promise<ActionResult> {
  return apiAction("POST", "/api/feedback", {
    subject_type: input.subjectType,
    subject_id: input.subjectId,
    kind: "rating",
    rating: input.rating,
    comment: input.comment,
    skip: input.skip ?? false,
  });
}

export async function submitLessonHelpfulAction(
  moduleId: string,
  helpful: boolean,
  comment: string,
): Promise<ActionResult> {
  const reason = comment.trim();
  return apiAction("POST", "/api/feedback", {
    subject_type: "module",
    subject_id: moduleId,
    kind: "helpful",
    helpful,
    comment: reason === "" ? undefined : reason,
  });
}
