"use client";

import type { ReactNode } from "react";
import { useActiveAnchor } from "@nayanjaiswal1/kit/hooks/use-active-anchor";
import type { TocEntry } from "@/lib/courses/markdown";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

interface ModuleTocProps {
  entries: TocEntry[];
  title?: string;
  renderTrailing?: (id: string) => ReactNode;
  className?: string;
}

function revealInList(li: HTMLElement | null) {
  const list = li?.parentElement;
  if (!li || !list) return;
  if (li.offsetTop < list.scrollTop || li.offsetTop + li.offsetHeight > list.scrollTop + list.clientHeight) {
    list.scrollTop = li.offsetTop - list.clientHeight / 2;
  }
}

export function ModuleToc({ entries, title, renderTrailing, className }: ModuleTocProps) {
  const { t } = useI18n();
  const activeId = useActiveAnchor(entries.map((entry) => entry.id));

  if (entries.length === 0) return null;

  return (
    <nav aria-label={title ?? t("On this page")} className={cn("flex flex-col gap-2", className)}>
      <p className="section-label border-b border-border pb-2">{title ?? t("On this page")}</p>
      <ul className="relative flex min-h-0 list-none flex-col gap-0.5 overflow-y-auto pe-2">
        {entries.map((entry) => (
          <li key={entry.id} ref={entry.id === activeId ? revealInList : undefined}>
            <a
              className={cn(
                "flex items-center justify-between gap-2 border-s-2 border-border py-1 ps-3 text-sm text-muted-foreground transition-colors duration-fast hover:text-foreground",
                entry.level === 2 ? "font-medium" : "ps-6",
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
