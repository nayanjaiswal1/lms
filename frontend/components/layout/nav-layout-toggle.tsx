"use client";

import { PanelTop } from "lucide-react";
import { Button } from "@/components/ui/button";
import { applyUiPreferences } from "@/lib/ui-prefs-client";

/** Sidebar layout only: moves the navigation to the top bar (the way back is in the top-bar user menu). */
export function NavLayoutToggle() {
  return (
    <Button
      aria-label="Move navigation to the top bar"
      className="nav-side-only h-8 w-8 shrink-0"
      size="icon"
      title="Move navigation to the top bar"
      variant="ghost"
      onClick={() => applyUiPreferences({ nav: "top" })}
    >
      <PanelTop aria-hidden className="h-4 w-4" />
    </Button>
  );
}
