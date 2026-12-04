"use client";

import { useKeyboardShortcut } from "@nayanjaiswal1/kit/hooks/use-keyboard-shortcut";
import { findPracticeShortcut, type PracticeShortcutId } from "@/lib/courses/practice-shortcuts";

const matches = (e: KeyboardEvent) =>
  !e.repeat && !(e.target instanceof Element && e.target.closest('[role="dialog"]')) && findPracticeShortcut(e) !== undefined;

export function usePracticeShortcuts(enabled: boolean, actions: Record<PracticeShortcutId, () => void>) {
  useKeyboardShortcut(enabled, matches, (e) => {
    const shortcut = findPracticeShortcut(e);
    if (shortcut) actions[shortcut.id]();
  }, true);
}
