"use client";

import { useCallback } from "react";
import { toast } from "sonner";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { importPathProgressAction } from "@/lib/paths/actions";
import { parseExport } from "@/lib/paths/progress-export";
import type { PathItem } from "@/lib/server/paths";

/** Returns a handler that restores a progress backup file onto this sheet (adds to current progress, never clears). */
export function useImportProgress(pathId: string, items: PathItem[]): (file: File) => Promise<void> {
  const queue = useProgressQueue();
  return useCallback(
    async (file: File) => {
      const parsed = parseExport(await file.text(), new Set(items.map((i) => i.topic_tag)));
      if ("error" in parsed) {
        toast.error(parsed.error);
        return;
      }
      if (parsed.updates.length === 0) {
        toast.info("Nothing in that file to restore on this sheet.");
        return;
      }
      // changes still waiting would be saved after the import and could overwrite it
      await queue.flush();
      const result = await importPathProgressAction(pathId, parsed.updates);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't import progress.");
        return;
      }
      queue.forget();
      toast.success(`Imported progress for ${parsed.updates.length} problems.`);
    },
    [pathId, items, queue],
  );
}
