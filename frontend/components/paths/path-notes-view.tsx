"use client";

import { useState } from "react";
import { PathNoteMistakes } from "@/components/paths/path-note-mistakes";
import { PathNoteQuestion } from "@/components/paths/path-note-question";
import { PathNotesPanel } from "@/components/paths/path-notes-panel";
import { noteText } from "@/lib/paths/note-text";
import type { PathMistake } from "@/lib/server/mistakes";
import type { PathItem } from "@/lib/server/paths";

const NO_ACTIVE = null;
const NOOP = () => {};

/** Only the problems that have a note or a saved mistake, each under its question and editable in place; the ones without a note are left out. */
export function PathNotesView({ items, mistakes }: { items: PathItem[]; mistakes: PathMistake[] }) {
  const byTopic = Map.groupBy(mistakes, (m) => m.topic_tag ?? "");
  // The cards are the problems that had a note when the view opened, so clearing a note while editing it doesn't make its card vanish.
  const [ids] = useState(() => new Set(items.filter((item) => noteText(item.notes) !== "" || byTopic.has(item.topic_tag)).map((item) => item.id)));
  const withNotes = items.filter((item) => ids.has(item.id));
  if (withNotes.length === 0) {
    return <p className="py-6 text-center text-sm text-muted-foreground">No notes or saved mistakes yet. Click a row in the table view to add one.</p>;
  }
  return <PathNotesPanel activeItemId={NO_ACTIVE} isEditing items={withNotes} renderHeader={(item) => (
        <>
          <PathNoteQuestion item={item} />
          {byTopic.has(item.topic_tag) && <PathNoteMistakes mistakes={byTopic.get(item.topic_tag) ?? []} />}
        </>
      )} onActiveChange={NOOP} />;
}
