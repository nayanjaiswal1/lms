"use client";

import Link from "next/link";
import { LayoutGrid, Table2, type LucideIcon } from "lucide-react";
import ROUTES from "@/lib/routes";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import type { PathPreferences } from "@/lib/server/paths";

export type IndexView = "cards" | "sheet";

interface IndexViewToggleProps {
  view: IndexView;
  /** The layout saved on the account (null = never chosen): picking it again sends nothing. */
  saved: PathPreferences["index_view"];
  /** The index route the toggle lives on (one per kind tab); default `/paths`. */
  basePath?: string;
}

const OPTIONS: { value: IndexView; label: string; icon: LucideIcon }[] = [
  { value: "cards", label: "Card view", icon: LayoutGrid },
  { value: "sheet", label: "Sheet view", icon: Table2 },
];

export function IndexViewToggle({ view, saved, basePath = ROUTES.PATHS }: IndexViewToggleProps) {
  const activeIndex = OPTIONS.findIndex((o) => o.value === view);
  return (
    // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- segmented view switch over links; not a form fieldset, so native tags would change the look
    <div aria-label="Layout" className="segmented" role="group">
      <span aria-hidden className="segmented-pill" style={{ "--i": activeIndex } as React.CSSProperties} />
      {OPTIONS.map((o) => {
        const qs = new URLSearchParams();
        // always explicit: a bare URL means "however I last left it"
        qs.set("layout", o.value);
        const Icon = o.icon;
        return (
          <Link
            aria-label={o.label}
            aria-pressed={o.value === view}
            className="segmented-item"
            href={`${basePath}?${qs.toString()}`}
            key={o.value}
            replace
            scroll={false}
            title={o.label}
            onClick={() => pathPreferencesSaver.queue({ index_view: o.value }, { index_view: saved })}
          >
            <Icon aria-hidden className="h-4 w-4" />
          </Link>
        );
      })}
    </div>
  );
}
