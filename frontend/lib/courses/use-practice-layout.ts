"use client";

import { useState, type RefObject } from "react";
import { useGroupRef, usePanelRef, type PanelImperativeHandle, type PanelSize } from "react-resizable-panels";
import type { PracticeSettings } from "@/lib/courses/practice-settings";

export type PracticeArrangement = PracticeSettings["practice_layout"];

export type PracticeSideTab = "description" | "submissions";

export interface PracticeLayout {
  sideTab: PracticeSideTab;
  sideHidden: boolean;
  editorCollapsed: boolean;
  consoleHidden: boolean;
  listOpen: boolean;
  settingsOpen: boolean;
}

const INITIAL: PracticeLayout = {
  sideTab: "description",
  sideHidden: false,
  editorCollapsed: false,
  consoleHidden: false,
  listOpen: false,
  settingsOpen: false,
};

/** The editor's height once collapsed: just its header strip. */
export const EDITOR_COLLAPSED_PX = 38;

/**
 * Panel sizes in percent. "default" stacks the console under the editor; "leet" puts it in a
 * third column, so the description gives up some width. `work` is the editor/console split.
 */
export const PRACTICE_SIZES: Record<PracticeArrangement, { columns: Record<string, number>; work: Record<string, number> }> = {
  default: { columns: { "practice-side": 45, "practice-work": 55 }, work: { "practice-editor": 60, "practice-console": 40 } },
  leet: { columns: { "practice-side": 32, "practice-work": 68 }, work: { "practice-editor": 60, "practice-console": 40 } },
};

type Flag = "sideHidden" | "editorCollapsed" | "consoleHidden";

/**
 * What is open and showing on the workspace, for this visit only. Panels are collapsed, never
 * unmounted, so the editor keeps its undo history; their sizes are the source of truth, so a
 * panel dragged shut and one closed by a button look the same.
 */
export function usePracticeLayout() {
  const [layout, setLayout] = useState(INITIAL);
  const patch = (changes: Partial<PracticeLayout>) => setLayout((prev) => ({ ...prev, ...changes }));
  const columns = useGroupRef();
  const rows = useGroupRef();
  const side = usePanelRef();
  const editor = usePanelRef();
  const output = usePanelRef();

  const track = (flag: Flag, limitPx: number) => (size: PanelSize) => {
    const next = size.inPixels <= limitPx;
    setLayout((prev) => (prev[flag] === next ? prev : { ...prev, [flag]: next }));
  };
  const set = (panel: RefObject<PanelImperativeHandle | null>, flag: Flag, collapsed: boolean) => {
    // The stacked small-screen layout has no panels, so the flag is set directly.
    if (!panel.current) patch({ [flag]: collapsed });
    else if (collapsed) panel.current.collapse();
    else panel.current.expand();
  };

  const maximized = layout.sideHidden && layout.consoleHidden;
  const toggleDescription = () => set(side, "sideHidden", !layout.sideHidden);
  const toggleMaximized = () => {
    if (!maximized && layout.editorCollapsed) set(editor, "editorCollapsed", false);
    set(side, "sideHidden", !maximized);
    set(output, "consoleHidden", !maximized);
  };
  const toggleEditor = () => {
    if (!layout.editorCollapsed && layout.consoleHidden) set(output, "consoleHidden", false);
    set(editor, "editorCollapsed", !layout.editorCollapsed);
  };
  const resetPanels = (arrangement: PracticeArrangement) => {
    patch({ sideHidden: false, editorCollapsed: false, consoleHidden: false });
    columns.current?.setLayout(PRACTICE_SIZES[arrangement].columns);
    rows.current?.setLayout(PRACTICE_SIZES[arrangement].work);
  };

  return {
    layout,
    patch,
    maximized,
    toggleDescription,
    toggleMaximized,
    toggleEditor,
    resetPanels,
    refs: { columns, rows, side, editor, output },
    onResize: {
      side: track("sideHidden", 1),
      editor: track("editorCollapsed", EDITOR_COLLAPSED_PX + 2),
      output: track("consoleHidden", 1),
    },
  };
}
