"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useState } from "react";
import { LayoutGrid, ListTree, X } from "lucide-react";

import { JournalTopicsTree } from "@/components/journal/journal-topics-tree";
import { cn } from "@/lib/utils";
import type { JournalEntry } from "@/lib/server/entries";

// The topic tree in both shells: a sticky rail on desktop (shell of
// components/courses/course-sidebar-rail.tsx, fixed w-72) and a right-anchored
// drawer on mobile (components/courses/course-sidebar-drawer.tsx).
export function JournalTopicsNav({ entries, currentTitle }: { entries: JournalEntry[]; currentTitle: string }) {
  const [open, setOpen] = useState(false);

  return (
    <>
      <aside className="relative hidden w-72 shrink-0 lg:sticky-rail lg:top-16 lg:flex lg:max-h-[calc(100dvh-4rem)] lg:flex-col lg:overflow-hidden lg:rounded-lg lg:border lg:border-sidebar-border lg:bg-sidebar">
        <div className="flex shrink-0 items-center gap-2 border-b border-sidebar-border px-5 py-4">
          <LayoutGrid aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
          <span className="text-sm font-semibold text-foreground">Topics</span>
        </div>
        <div className="overflow-y-auto">
          <JournalTopicsTree entries={entries} />
        </div>
      </aside>

      <div className="app-subheader -mx-4 flex items-center gap-3 border-b border-border bg-background/95 px-4 py-3 backdrop-blur-sm sm:-mx-6 sm:px-6 lg:hidden">
        <span className="min-w-0 flex-1 truncate text-sm font-medium">{currentTitle}</span>
        <Button aria-label="Open topics"
          className="touch-target flex shrink-0 items-center gap-1.5 rounded-md border border-border px-3 text-xs font-medium transition-colors duration-fast hover:bg-muted"
          type="button"
          variant="unstyled"
          onClick={() => setOpen(true)}
        >
          <ListTree aria-hidden className="h-4 w-4" />
          Topics
        </Button>
      </div>

      {open && (
        <Button aria-label="Close topics"
          className="sidebar-drawer-backdrop"
          type="button"
          variant="unstyled"
          onClick={() => setOpen(false)}
        />
      )}

      <aside
        aria-hidden={!open}
        aria-label="Journal topics"
        className={cn(
          "fixed inset-y-0 right-0 z-modal flex w-72 sidebar-drawer-right flex-col border-l border-sidebar-border bg-sidebar transition-transform duration-normal ease-smooth lg:hidden",
          "safe-top safe-bottom safe-right",
          open ? "translate-x-0" : "translate-x-full",
        )}
        inert={!open}
      >
        <div className="flex-between border-b border-sidebar-border px-4 py-4">
          <span className="text-sm font-semibold">Topics</span>
          <Button aria-label="Close topics"
            className="touch-target flex items-center justify-center rounded-md transition-colors duration-fast hover:bg-accent/60"
            type="button"
            variant="unstyled"
            onClick={() => setOpen(false)}
          >
            <X aria-hidden className="h-5 w-5" />
          </Button>
        </div>
        <JournalTopicsTree entries={entries} onNavigate={() => setOpen(false)} />
      </aside>
    </>
  );
}
