import "server-only";

import { apiGet } from "@/lib/server/api";
import { entriesToPage, type Page } from "@nayanjaiswal1/kit/lib/pagination";

export type ActivityKind =
  | "module_completed"
  | "course_completed"
  | "quiz_attempt"
  | "reflection"
  | "path_problem_solved"
  | "lab_completed"
  | "card_reviewed"
  | "annotation:highlight"
  | "annotation:mistake";

export interface ActivityEntry {
  key: string;
  kind: ActivityKind;
  occurred_at: string;
  day: string;
  title: string;
  summary?: string;
  ref_id?: string;
  ref_type?: string;
  ref_slug?: string;
  count?: number;
}

interface ActivityEnvelope {
  entries?: ActivityEntry[];
  next_cursor?: string;
}

export async function getActivity(opts?: { limit?: number; cursor?: string }): Promise<Page<ActivityEntry>> {
  const params = new URLSearchParams();
  if (opts?.limit) params.set("limit", String(opts.limit));
  if (opts?.cursor) params.set("cursor", opts.cursor);

  const qs = params.toString();
  return entriesToPage(await apiGet<ActivityEnvelope>(`/api/activity${qs ? `?${qs}` : ""}`));
}
