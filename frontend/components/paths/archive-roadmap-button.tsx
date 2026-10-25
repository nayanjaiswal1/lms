"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Archive, ArchiveRestore } from "lucide-react";
import { Button } from "@/components/ui/button";
import { updatePathAction } from "@/lib/paths/actions";

export function ArchiveRoadmapButton({ pathId, archived }: { pathId: string; archived: boolean }) {
  const [pending, setPending] = useState(false);

  async function handleClick() {
    setPending(true);
    const result = await updatePathAction(pathId, { status: archived ? "active" : "archived" });
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't update this roadmap.");
      return;
    }
    toast.success(archived ? "Roadmap reactivated." : "Roadmap archived.");
  }

  return (
    <Button disabled={pending} size="sm" variant="outline" onClick={handleClick}>
      {archived ? (
        <ArchiveRestore aria-hidden className="mr-2 h-4 w-4" />
      ) : (
        <Archive aria-hidden className="mr-2 h-4 w-4" />
      )}
      {pending ? "Saving…" : archived ? "Reactivate" : "Archive"}
    </Button>
  );
}
