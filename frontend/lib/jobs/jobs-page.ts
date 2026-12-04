import { apiAction, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { Job } from "@/lib/jobs/types";

export const JOBS_PAGE_SIZE = 50;

interface JobListEnvelope {
  jobs: Job[];
  next_cursor?: string;
}

export function jobsToPage(envelope: JobListEnvelope): Page<Job> {
  return { items: envelope.jobs ?? [], next_cursor: envelope.next_cursor || undefined };
}

export async function apiActionJobsPage(path: string): Promise<ActionResult<Page<Job>>> {
  const res = await apiAction<JobListEnvelope>("GET", path);
  if (!res.ok || !res.data) return { error: res.error ?? "Couldn't load more.", status: res.status };
  return { ok: true, data: jobsToPage(res.data) };
}
