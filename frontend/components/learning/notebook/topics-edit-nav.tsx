"use client";

import { useState } from "react";
import { Check, Pencil } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";

// Explorer-style panel: a slim TOPICS header with icon actions over a dense tree.
export function TopicsEditNav({ actions, children }: { actions?: React.ReactNode; children: React.ReactNode }) {
  const [editing, setEditing] = useState(false);
  return (
    <nav
      aria-label="Topics"
      className="group/nav flex max-h-[60dvh] flex-col overflow-hidden rounded-lg border bg-card/40 lg:h-full lg:max-h-none lg:rounded-none lg:border-0 lg:border-r"
      data-editing={editing}
    >
      <div className="flex h-9 shrink-0 items-center gap-0.5 border-b pl-3 pr-1">
        <span className="flex-1 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">Topics</span>
        {actions}
        <Button
          aria-label={editing ? "Done editing topics" : "Edit topics"}
          aria-pressed={editing}
          className={cn("size-11 lg:size-7", editing && "bg-muted text-foreground")}
          onClick={() => setEditing((e) => !e)}
          size="icon"
          title={editing ? "Done" : "Edit topics"}
          variant="ghost"
        >
          {editing ? <Check aria-hidden className="size-3.5" /> : <Pencil aria-hidden className="size-3.5" />}
        </Button>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain py-1">{children}</div>
    </nav>
  );
}
