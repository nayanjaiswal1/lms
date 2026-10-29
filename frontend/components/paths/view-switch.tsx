"use client";

import { List, Map as MapIcon, Table2 } from "lucide-react";
import { Button } from "@/components/ui/button";

const OPTIONS = {
  list: { label: "List view", icon: List },
  table: { label: "Table view", icon: Table2 },
  map: { label: "Map view", icon: MapIcon },
} as const;

export type PathViewMode = keyof typeof OPTIONS;
export const PATH_VIEW_MODES = ["list", "table", "map"] as const;

interface ViewSwitchProps {
  views: readonly PathViewMode[];
  view: PathViewMode;
  onChange: (view: PathViewMode) => void;
}

/** The icon switcher between a path's layouts; the active one is a sliding pill. */
export function ViewSwitch({ views, view, onChange }: ViewSwitchProps) {
  return (
    // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- segmented view switch over buttons; not a form fieldset, so native tags would change the look
    <div aria-label="View" className="segmented" role="group">
      <span aria-hidden className="segmented-pill" style={{ "--i": views.indexOf(view) } as React.CSSProperties} />
      {views.map((value) => {
        const { label, icon: Icon } = OPTIONS[value];
        return (
          <Button
            aria-label={label}
            aria-pressed={value === view}
            className="segmented-item"
            key={value}
            title={label}
            type="button"
            variant="unstyled"
            onClick={() => onChange(value)}
          >
            <Icon aria-hidden className="h-4 w-4" />
          </Button>
        );
      })}
    </div>
  );
}
