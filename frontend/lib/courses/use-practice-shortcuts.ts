"use client";

import { useKeyboardShortcut } from "@/hooks/use-keyboard-shortcut";
import { findPracticeShortcut, type PracticeShortcutId } from "@/lib/courses/practice-shortcuts";

// Keys typed in a dialog (settings, problem list, report) belong to the dialog.
const matches = (e: KeyboardEvent) =>
  !e.repeat && !(e.target instanceof Element && e.target.closest('[role="dialog"]')) && findPracticeShortcut(e) !== undefined;

export function usePracticeShortcuts(enabled: boolean, actions: Record<PracticeShortcutId, () => void>) {
  // Capture phase: otherwise the editor takes Ctrl+Enter and inserts a line.
  useKeyboardShortcut(enabled, matches, (e) => {
    const shortcut = findPracticeShortcut(e);
    if (shortcut) actions[shortcut.id]();
  }, true);
}
