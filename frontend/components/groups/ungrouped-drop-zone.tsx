"use client";

import { useRef } from "react";
import { toast } from "sonner";

import { moveGroupAction } from "@/app/(app)/groups/actions";

const DROP_HIGHLIGHT = ["ring-2", "ring-primary", "bg-primary/5"];

// Drop target for pulling a group out to the top level — the tree itself
// has no "top level" node to drop on.
export function UngroupedDropZone() {
  const ref = useRef<HTMLDivElement>(null);

  async function handleDrop(e: React.DragEvent) {
    e.preventDefault();
    ref.current?.classList.remove(...DROP_HIGHLIGHT);
    const draggedId = e.dataTransfer.getData("text/plain");
    if (!draggedId) return;
    const res = await moveGroupAction(draggedId, null);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Moved to the top level.");
  }

  return (
    <div
      className="rounded-md border border-dashed border-border px-3 py-2 text-sm text-muted-foreground"
      ref={ref}
      onDragEnter={(e) => {
        e.preventDefault();
        ref.current?.classList.add(...DROP_HIGHLIGHT);
      }}
      onDragLeave={() => ref.current?.classList.remove(...DROP_HIGHLIGHT)}
      onDragOver={(e) => {
        e.preventDefault();
        e.dataTransfer.dropEffect = "move";
      }}
      onDrop={handleDrop}
    >
      Drop here to move to the top level
    </div>
  );
}
