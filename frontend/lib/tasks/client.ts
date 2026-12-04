import type {
  BreakdownProposal,
  PatchResult,
  Energy,
  NowResponse,
  PlanToday,
  StuckReason,
  StuckResolution,
  Task,
  TaskPatch,
  WeeklyRecap,
} from "@/lib/tasks/types";
import { apiFetch } from "@/lib/client/api";

const TASKS_API_BASE = "/tasks";

class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(
  method: "GET" | "POST" | "PATCH" | "PUT",
  path: string,
  body?: unknown,
): Promise<T> {
  const data = await apiFetch<T>(`${TASKS_API_BASE}${path}`, {
    method,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  if (data === null || data === undefined) {
    throw new ApiError(0, "Request failed. Check your connection and try again.");
  }
  return data;
}

export const tasksApi = {
  captureTask: (raw: string) => request<Task>("POST", "", { raw }),

  getNow: (energy: Energy, availableMin?: number) =>
    request<NowResponse>(
      "GET",
      `/now?energy=${energy}${availableMin ? `&availableMin=${availableMin}` : ""}`,
    ),

  getInbox: () => request<Task[]>("GET", "/inbox"),
  patchTask: (id: string, patch: TaskPatch) =>
    request<PatchResult>("PATCH", `/${id}`, patch),

  completeTask: (id: string) => request<PatchResult>("PATCH", `/${id}`, { status: "done" }),
  pauseTask: (id: string, resumeNote: string) =>
    request<PatchResult>("PATCH", `/${id}`, { status: "paused", resume_note: resumeNote }),
  stuckTask: (id: string, reason: StuckReason) =>
    request<StuckResolution>("POST", `/${id}/stuck`, { reason }),

  proposeBreakdown: (id: string) =>
    request<BreakdownProposal>("POST", `/${id}/breakdown`),
  confirmBreakdown: (id: string, proposal: BreakdownProposal) =>
    request<Task[]>("POST", `/${id}/breakdown/confirm`, proposal),

  getPlanToday: () => request<PlanToday>("GET", "/plan/today"),
  postPlanToday: (taskIds: string[]) =>
    request<PlanToday>("POST", "/plan/today", { task_ids: taskIds }),

  getDecayed: () => request<Task[]>("GET", "/archive/decayed"),
  reviveTask: (id: string) => request<PatchResult>("PATCH", `/${id}`, { status: "inbox" }),
  getWeeklyRecap: () => request<WeeklyRecap>("GET", "/recap/weekly"),

  putEnergy: (energy: Energy) => request<null>("PUT", "/me/energy", { energy }),
};
