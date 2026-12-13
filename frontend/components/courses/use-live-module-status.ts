"use client";

import { useCallback } from "react";
import { useQueuedStatuses } from "@/components/paths/progress-sync-context";
import { moduleStatus } from "@/lib/courses/progress";
import type { ModuleProgress } from "@/lib/server/courses";

export function useLiveModuleStatus(moduleIds: readonly string[], progress: ModuleProgress[]) {
  const queued = useQueuedStatuses(moduleIds);
  return useCallback(
    (id: string): ModuleProgress["status"] => {
      const q = queued.get(id);
      const served = moduleStatus(id, progress);
      if (q === "done") return "completed";
      if (q === "todo" && served === "completed") return "not_started";
      return served;
    },
    [queued, progress],
  );
}
