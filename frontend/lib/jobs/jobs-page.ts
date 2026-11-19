import { apiAction, type ActionResult } from "@/lib/server/api";
import type { Page } from "@/lib/pagination";
import type { Job } from "@/lib/jobs/types";

/** Rows per page for both job lists (platform + org). */
export const JOBS_PAGE_SIZE = 50;

/** The jobs endpoints answer { jobs, next_cursor } with "" on the last page. */
interface JobListEnvelope {
  jobs: Job[];
  next_cursor?: string;
}

/** Puts a jobs envelope in the standard Page shape (lib/pagination.ts). */
export function jobsToPage(envelope: JobListEnvelope): Page<Job> {
  return { items: envelope.jobs ?? [], next_cursor: envelope.next_cursor || undefined };
}

/** Server-action page fetch for a jobs list (lib/use-infinite-page.ts): never throws. */
export async function apiActionJobsPage(path: string): Promise<ActionResult<Page<Job>>> {
  const res = await apiAction<JobListEnvelope>("GET", path);
  if (!res.ok || !res.data) return { error: res.error ?? "Couldn't load more.", status: res.status };
  return { ok: true, data: jobsToPage(res.data) };
}
