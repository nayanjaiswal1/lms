"use client";

import type { ReactNode } from "react";
import { Checkbox } from "@/components/ui/checkbox";
import { useGuest } from "@/components/paths/guest-context";
import { cn } from "@/lib/utils";
import type { PathItem } from "@/lib/server/paths";

/** One roadmap module for a signed-out visitor: a checkbox kept in this browser, and today's items highlighted. */
export function GuestModuleItem({ item, children }: { item: PathItem; children: ReactNode }) {
  const { store, positions, state } = useGuest();
  const done = state.done.has(item.topic_tag);
  const position = positions.get(item.topic_tag) ?? 0;
  const planned = state.today !== null && position >= state.today.from && position <= state.today.to;

  return (
    <li className={cn("flex items-start gap-3 rounded-md border border-border p-3", planned && "border-primary bg-primary/5")}>
      <Checkbox
        aria-label={done ? `Mark "${item.title}" incomplete` : `Mark "${item.title}" complete`}
        checked={done}
        className="touch-target"
        onCheckedChange={() => store.toggle(item.topic_tag)}
      />
      <div className={cn("flex min-w-0 flex-1", done && "opacity-70")}>{children}</div>
    </li>
  );
}
