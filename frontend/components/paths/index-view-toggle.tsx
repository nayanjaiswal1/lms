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
}

export function IndexViewToggle({ view, saved }: IndexViewToggleProps) {
  // always explicit: a bare URL means "however I last left it"
  const options: SegmentedOption<IndexView>[] = [
    { value: "cards", label: "Card view", icon: LayoutGrid, href: `${ROUTES.PATHS}?layout=cards` },
    { value: "sheet", label: "Sheet view", icon: Table2, href: `${ROUTES.PATHS}?layout=sheet` },
  ];
  return <Segmented ariaLabel="Layout" options={options} value={view} onChange={(v) => pathPreferencesSaver.queue({ index_view: v }, { index_view: saved })} />;
}
