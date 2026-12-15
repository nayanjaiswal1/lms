import type { ModuleProgress } from "@/lib/server/courses";

export function moduleStatus(moduleId: string, progress: ModuleProgress[]): ModuleProgress["status"] {
  return progress.find((p) => p.module_id === moduleId)?.status ?? "not_started";
}

export function computeCompletion(moduleIds: string[], progress: ModuleProgress[]): { completed: number; total: number } {
  const completed = moduleIds.filter((id) => moduleStatus(id, progress) === "completed").length;
  return { completed, total: moduleIds.length };
}

export const LOCKED_MODULE_HINT = "Complete the previous lesson to unlock this one.";

export function minReadSecondsFor(estimatedMinutes: number | null | undefined): number {
  if (!estimatedMinutes || estimatedMinutes <= 0) return 0;
  return Math.min(180, Math.round(estimatedMinutes * 60 * 0.3));
}
