"use client";

import Link from "next/link";
import { List, Table2, type LucideIcon } from "lucide-react";
import ROUTES from "@/lib/routes";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import type { PathPreferences } from "@/lib/server/paths";

export type PathView = "list" | "table";

interface ViewToggleProps {
  activeSlug: string;
  view: PathView;
  /** The view the user has saved on their account (null = never chosen): picking it again sends nothing. */
  saved: PathPreferences["view"];
  /** Other active query params to carry over when switching view. */
  extraParams?: Record<string, string | undefined>;
}

const OPTIONS: { value: PathView; label: string; icon: LucideIcon }[] = [
  { value: "list", label: "List view", icon: List },
  { value: "table", label: "Table view", icon: Table2 },
];

export function ViewToggle({ activeSlug, view, saved, extraParams }: ViewToggleProps) {
  const activeIndex = OPTIONS.findIndex((option) => option.value === view);
  return (
    <div aria-label="View" className="segmented" role="group">
      <span aria-hidden className="segmented-pill" style={{ "--i": activeIndex } as React.CSSProperties} />
      {OPTIONS.map((option) => {
        const qs = new URLSearchParams();
        for (const [key, value] of Object.entries(extraParams ?? {})) {
          if (value) qs.set(key, value);
        }
        // always explicit: a bare URL means "however I last left it", so "list" has to be spelled out
        qs.set("view", option.value);
        const query = qs.toString();
        const Icon = option.icon;
        return (
          <Link
            aria-label={option.label}
            aria-pressed={option.value === view}
            className="segmented-item"
            href={`${ROUTES.learningPath(activeSlug)}${query ? `?${query}` : ""}`}
            key={option.value}
            replace
            scroll={false}
            title={option.label}
            onClick={() => pathPreferencesSaver.queue({ view: option.value }, { view: saved })}
          >
            <Icon aria-hidden className="h-4 w-4" />
          </Link>
        );
      })}
    </div>
  );
}
