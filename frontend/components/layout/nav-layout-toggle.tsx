"use client";

import { PanelLeft, PanelTop } from "lucide-react";
import { Button } from "@/components/ui/button";
import { applyUiPreferences, currentNav } from "@/lib/ui-prefs-client";

/** Switches the navigation between the sidebar and the top bar; the saved account preference follows. */
export function NavLayoutToggle() {
  return (
    <>
      <Button
        aria-label="Move navigation to the top bar"
        className="nav-side-only h-8 w-8 shrink-0"
        size="icon"
        title="Move navigation to the top bar"
        variant="ghost"
        onClick={() => applyUiPreferences({ nav: currentNav() === "top" ? "sidebar" : "top" })}
      >
        <PanelTop aria-hidden className="h-4 w-4" />
      </Button>
      <Button
        aria-label="Move navigation to the sidebar"
        className="nav-top-only h-8 w-8 shrink-0"
        size="icon"
        title="Move navigation to the sidebar"
        variant="ghost"
        onClick={() => applyUiPreferences({ nav: currentNav() === "top" ? "sidebar" : "top" })}
      >
        <PanelLeft aria-hidden className="h-4 w-4" />
      </Button>
    </>
  );
}
