"use client";

import type { ReactNode } from "react";
import { useActiveAnchor } from "@/hooks/use-active-anchor";
import type { TocEntry } from "@/lib/courses/markdown";
import { cn } from "@/lib/utils";

interface ModuleTocProps {
  entries: TocEntry[];
  title?: string;
  /** Extra content at the end of an entry's row (e.g. a count); the entry's id is passed. */
  renderTrailing?: (id: string) => ReactNode;
  className?: string;
}

/** Keeps the highlighted entry inside the scrolling list (scrolls the list itself, never the page). */
function revealInList(li: HTMLElement | null) {
  const list = li?.parentElement;
  if (!li || !list) return;
  if (li.offsetTop < list.scrollTop || li.offsetTop + li.offsetHeight > list.scrollTop + list.clientHeight) {
    list.scrollTop = li.offsetTop - list.clientHeight / 2;
  }
}

export function ModuleToc({ entries, title = "On this page", renderTrailing, className }: ModuleTocProps) {
  const activeId = useActiveAnchor(entries.map((entry) => entry.id));

  if (entries.length === 0) return null;

  return (
    <nav aria-label={title} className={cn("flex flex-col gap-2", className)}>
      <p className="section-label border-b border-border pb-2">{title}</p>
      <ul className="relative flex min-h-0 list-none flex-col gap-0.5 overflow-y-auto pr-2">
        {entries.map((entry) => (
          <li key={entry.id} ref={entry.id === activeId ? revealInList : undefined}>
            {/* Plain anchor, not next/link: this is a same-page fragment
                scroll, and next/link's client routing mishandles hash-only
                hrefs (it can jump to the wrong heading). */}
            <a
              className={cn(
                "flex items-center justify-between gap-2 border-l-2 border-border py-1 pl-3 text-sm text-muted-foreground transition-colors duration-fast hover:text-foreground",
                entry.level === 2 ? "font-medium" : "pl-6",
                entry.id === activeId && "border-primary font-medium text-primary hover:text-primary",
              )}
              href={`#${entry.id}`}
            >
              <span className="truncate">{entry.text}</span>
              {renderTrailing?.(entry.id)}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
}
