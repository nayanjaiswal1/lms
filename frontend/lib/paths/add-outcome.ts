import { toast } from "sonner";

import type { AddPathItemResult } from "@/lib/server/paths";

export function announceAddOutcome(result: AddPathItemResult | undefined) {
  if (!result?.match) return;
  if (result.outcome === "merged") toast.info(`“${result.match.title}” is already here; its notes were combined.`);
  else if (result.outcome === "linked")
    toast.info(`Linked to “${result.match.title}” in ${result.match.in}: progress and notes are shared.`);
}
