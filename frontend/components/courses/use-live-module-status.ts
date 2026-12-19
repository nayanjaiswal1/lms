"use client";

import { useCallback } from "react";
import { useQueuedStatuses } from "@/components/paths/progress-sync-context";
import { moduleStatus } from "@/lib/courses/progress";
import type { ModuleProgress } from "@/lib/server/courses";
import { isDone } from "@/lib/paths/status";

export function useLiveModuleStatus(moduleIds: readonly string[], progress: ModuleProgress[]) {
  const queued = useQueuedStatuses(moduleIds);
  return useCallback(
    (id: string): ModuleProgress["status"] => {
      const q = queued.get(id);
      const served = moduleStatus(id, progress);
      if (q && isDone(q)) return "completed";
      if (q && !isDone(q) && served === "completed") return "not_started";
      return served;
    },
    [queued, progress],
  );
}
