"use client";

import { useState } from "react";
import { Check, Pencil } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";

export function TopicsEditNav({ children }: { children: React.ReactNode }) {
  const [editing, setEditing] = useState(false);
  return (
    <nav aria-label="Topics" className="group/nav flex flex-col gap-1 lg:sticky lg:top-4 lg:max-h-[calc(100dvh-8rem)] lg:overflow-y-auto" data-editing={editing}>
      <div className="flex items-center justify-between pb-1">
        <span className="px-2 text-xs font-medium text-muted-foreground">Topics</span>
        <Button aria-pressed={editing} onClick={() => setEditing((e) => !e)} size="sm" variant={editing ? "secondary" : "ghost"}>
          {editing ? <Check aria-hidden className="size-3.5" /> : <Pencil aria-hidden className="size-3.5" />}
          {editing ? "Done" : "Edit"}
        </Button>
      </div>
      {children}
    </nav>
  );
}
