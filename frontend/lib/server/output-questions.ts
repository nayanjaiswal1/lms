import "server-only";

import { apiAction } from "@/lib/server/api";
import type { OutputQuestion } from "@/lib/output-questions/grade";

export async function getOutputQuestions(courseID: string): Promise<OutputQuestion[]> {
  const res = await apiAction<OutputQuestion[]>("GET", `/api/courses/${courseID}/output-questions`);
  if (!res.ok || !res.data) throw new Error(res.error ?? "Could not load the output questions.");
  return res.data;
}
