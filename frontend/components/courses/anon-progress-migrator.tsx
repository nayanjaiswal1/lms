"use client";

import { useEffect, useRef } from "react";
import { listAnonProgress, clearAnonProgress } from "@/lib/courses/anon-progress";
import { migrateAnonProgressAction } from "@/lib/courses/actions";
import type { AuthUser } from "@/lib/server/auth";

interface AnonProgressMigratorProps {
  user: AuthUser | null;
}

export function AnonProgressMigrator({ user }: AnonProgressMigratorProps) {
  const ranRef = useRef(false);

  useEffect(() => {
    if (!user || ranRef.current) return;
    ranRef.current = true;
    for (const { courseId, progress } of listAnonProgress()) {
      void migrateAnonProgressAction(courseId, {
        completed_module_ids: progress.completedModuleIds,
        notes: progress.notes,
        reflections: progress.reflections,
      }).then((result) => {
        if (result.ok) clearAnonProgress(courseId);
      });
    }
  }, [user]);

  return null;
}
