"use client";

import { LayoutGrid, Table2 } from "lucide-react";
import ROUTES from "@/lib/routes";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import type { PathPreferences } from "@/lib/server/paths";
import { Segmented, type SegmentedOption } from "@/components/shared/segmented";

export type IndexView = "cards" | "sheet";

interface IndexViewToggleProps {
  view: IndexView;
  /** The layout saved on the account (null = never chosen): picking it again sends nothing. */
  saved: PathPreferences["index_view"];
  /** The index route the toggle lives on (one per kind tab); default `/paths`. */
  basePath?: string;
}

export function IndexViewToggle({ view, saved, basePath = ROUTES.PATHS }: IndexViewToggleProps) {
  // always explicit: a bare URL means "however I last left it"
  const options: SegmentedOption<IndexView>[] = [
    { value: "cards", label: "Card view", icon: LayoutGrid, href: `${basePath}?layout=cards` },
    { value: "sheet", label: "Sheet view", icon: Table2, href: `${basePath}?layout=sheet` },
  ];
  return <Segmented ariaLabel="Layout" options={options} value={view} onChange={(v) => pathPreferencesSaver.queue({ index_view: v }, { index_view: saved })} />;
}
