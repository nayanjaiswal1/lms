"use client";

import { useState, type ReactNode } from "react";
import { PathNoteMistakes } from "@/components/paths/path-note-mistakes";
import { PathNoteQuestion } from "@/components/paths/path-note-question";
import { PathNotesPanel } from "@/components/paths/path-notes-panel";
import { noteText } from "@/lib/paths/note-text";
import type { PathMistake } from "@/lib/server/mistakes";
import type { PathItem } from "@/lib/server/paths";

const NO_ACTIVE = null;
const NOOP = () => {};

export function PathNotesView({ items, mistakes, clearFilter }: { items: PathItem[]; mistakes: PathMistake[]; clearFilter: ReactNode }) {
  const byTopic = Map.groupBy(mistakes, (m) => m.topic_tag ?? "");
  const [ids] = useState(() => new Set(items.filter((item) => noteText(item.notes) !== "" || byTopic.has(item.topic_tag)).map((item) => item.id)));
  const withNotes = items.filter((item) => ids.has(item.id));
  if (withNotes.length === 0) {
    return (
      <div className="flex flex-col items-center gap-3 py-6 text-center text-sm text-muted-foreground">
        <p>{clearFilter ? "No notes or saved mistakes match this filter." : "No notes or saved mistakes yet. Click a row in the table view to add one."}</p>
        {clearFilter}
      </div>
    );
  }
  return <PathNotesPanel activeItemId={NO_ACTIVE} isEditing items={withNotes} renderHeader={(item) => (
        <>
          <PathNoteQuestion item={item} />
          {byTopic.has(item.topic_tag) && <PathNoteMistakes mistakes={byTopic.get(item.topic_tag) ?? []} />}
        </>
      )} onActiveChange={NOOP} />;
}
