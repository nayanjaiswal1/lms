export type PracticeShortcutId =
  | "run" | "submit" | "previous" | "next" | "list" | "description" | "reset" | "format" | "timer" | "settings";

export interface PracticeShortcut {
  id: PracticeShortcutId;
  label: string;
  keys: string[];
  matches: (e: KeyboardEvent) => boolean;
}

// Matched on e.code (the physical key): with Alt held, e.key is a different character on macOS.
const mod = (code: string) => (e: KeyboardEvent) =>
  (e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.code === code;
const alt = (code: string, shift = false) => (e: KeyboardEvent) =>
  e.altKey && !e.ctrlKey && !e.metaKey && e.shiftKey === shift && e.code === code;

/** The one list both the key handler and the settings dialog read. */
export const PRACTICE_SHORTCUTS: readonly PracticeShortcut[] = [
  { id: "run", label: "Run code", keys: ["Ctrl / ⌘", "'"], matches: mod("Quote") },
  { id: "submit", label: "Submit code", keys: ["Ctrl / ⌘", "Enter"], matches: mod("Enter") },
  { id: "previous", label: "Previous problem", keys: ["Alt", "["], matches: alt("BracketLeft") },
  { id: "next", label: "Next problem", keys: ["Alt", "]"], matches: alt("BracketRight") },
  { id: "list", label: "Open problem list", keys: ["Alt", "L"], matches: alt("KeyL") },
  { id: "description", label: "Show or hide the description", keys: ["Alt", "Shift", "D"], matches: alt("KeyD", true) },
  { id: "reset", label: "Reset to starter code", keys: ["Alt", "Shift", "R"], matches: alt("KeyR", true) },
  { id: "format", label: "Format code", keys: ["Alt", "Shift", "F"], matches: alt("KeyF", true) },
  { id: "timer", label: "Start or pause the timer", keys: ["Alt", "Shift", "T"], matches: alt("KeyT", true) },
  { id: "settings", label: "Open settings", keys: ["Alt", "Shift", "S"], matches: alt("KeyS", true) },
];

/** Handled by the editor itself; listed so learners can find them. */
export const PRACTICE_EDITOR_SHORTCUTS: readonly Pick<PracticeShortcut, "label" | "keys">[] = [
  { label: "Toggle line comment", keys: ["Ctrl / ⌘", "/"] },
  { label: "Find", keys: ["Ctrl / ⌘", "F"] },
  { label: "Select next match", keys: ["Ctrl / ⌘", "D"] },
  { label: "Undo", keys: ["Ctrl / ⌘", "Z"] },
];

export const findPracticeShortcut = (e: KeyboardEvent): PracticeShortcut | undefined =>
  PRACTICE_SHORTCUTS.find((s) => s.matches(e));
