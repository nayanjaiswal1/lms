import "server-only";

import { apiGet, apiGetPage } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { Contest, ContestBoard } from "@/lib/contests/types";
import type { PracticeProblem } from "@/lib/courses/practice-types";

export async function getContests(cursor?: string): Promise<Page<Contest>> {
  return apiGetPage<Contest>("/api/contests", cursor);
}

export async function getContest(id: string): Promise<Contest> {
  return apiGet<Contest>(`/api/contests/${encodeURIComponent(id)}`);
}

export async function getContestBoard(id: string): Promise<ContestBoard> {
  return apiGet<ContestBoard>(`/api/contests/${encodeURIComponent(id)}/board`);
}

export async function getContestProblems(id: string): Promise<PracticeProblem[]> {
  return apiGet<PracticeProblem[]>(`/api/contests/${encodeURIComponent(id)}/problems`);
}
