"use client";

import { useState } from "react";
import { PathNoteQuestion } from "@/components/paths/path-note-question";
import { PathNotesPanel } from "@/components/paths/path-notes-panel";
import { noteText } from "@/lib/paths/note-text";
import type { PathItem } from "@/lib/server/paths";

const NO_ACTIVE = null;
const NOOP = () => {};

/** Only the problems that have a note, each under its question and editable in place; the ones without a note are left out. */
export function PathNotesView({ items }: { items: PathItem[] }) {
  // The cards are the problems that had a note when the view opened, so clearing a note while editing it doesn't make its card vanish.
  const [ids] = useState(() => new Set(items.filter((item) => noteText(item.notes) !== "").map((item) => item.id)));
  const withNotes = items.filter((item) => ids.has(item.id));
  if (withNotes.length === 0) {
    return <p className="py-6 text-center text-sm text-muted-foreground">No notes yet. Click a row in the table view to add one.</p>;
  }
  return <PathNotesPanel activeItemId={NO_ACTIVE} isEditing items={withNotes} renderHeader={(item) => <PathNoteQuestion item={item} />} onActiveChange={NOOP} />;
}
