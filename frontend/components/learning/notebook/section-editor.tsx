"use client";

import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import { Segmented } from "@/components/shared/segmented";
import { DebouncedSaver } from "@/lib/debounced-saver";
import {
  applyChanges,
  bump,
  dropFailed,
  move,
  NO_CHANGES,
  NOTEBOOK_VIEWS,
  toBatch,
  type NotebookPrefs,
  type Queue,
  type QueueItem,
  type SectionChanges,
  type SectionFields,
} from "@/lib/learning/notebook";
import { useNotebookPrefs } from "@/lib/learning/use-notebook-prefs";
import type { SectionView } from "@/lib/server/concepts";
import { editSectionsAction } from "@/app/(app)/learning/subjects/actions";
import { AddSection } from "./add-section";
import { SectionBlock } from "./section-block";

const VIEW_OPTIONS = NOTEBOOK_VIEWS.map((value) => ({ value, label: value === "edit" ? "Edit" : "Read" }));

interface SectionEditorProps {
  concept: string;
  sections: SectionView[];
  saved: NotebookPrefs;
}

/**
 * The concept page as blocks. A change shows at once; changes made within a moment go to the server as one
 * request; if it fails, only the changes in that request go back to what the server holds.
 */
export function SectionEditor({ concept, sections, saved }: SectionEditorProps) {
  const [changes, setChanges] = useState<SectionChanges>(NO_CHANGES);
  const [epochs, setEpochs] = useState<Record<string, number>>({});
  const { view, change } = useNotebookPrefs(saved);
  const saver = useMemo(
    () =>
      new DebouncedSaver<Queue>(async (queue) => editSectionsAction(concept, toBatch(queue as Queue)), {
        onError: (message, failed) => {
          toast.error(message);
          const items = Object.values(failed as Queue);
          setChanges((c) => dropFailed(c, items));
          // The text boxes of a block whose edit failed still hold what was typed; remount just those with the server's text.
          setEpochs((e) => bump(e, items));
        },
      }),
    [concept],
  );
  useEffect(() => saver.flushWhenHidden(), [saver]);

  const shown = applyChanges(sections, changes);
  const queue = (key: string, item: QueueItem) => saver.queue({ [key]: item });

  function setField(id: string, field: keyof SectionFields, value: string) {
    setChanges((c) => ({ ...c, fields: { ...c.fields, [id]: { ...c.fields[id], [field]: value } } }));
    queue(`f:${id}:${field}`, { op: "field", id, field, value });
  }
  function reorder(id: string, by: -1 | 1) {
    const ids = move(shown.map((s) => s.id), id, by);
    setChanges((c) => ({ ...c, order: ids }));
    queue("o", { op: "order", ids });
  }
  function remove(id: string) {
    setChanges((c) => ({ ...c, removed: [...c.removed, id] }));
    queue(`d:${id}`, { op: "delete", id });
  }

  return (
    <section className="flex flex-col gap-4" onBlur={() => void saver.flush()}>
      <div className="flex items-center justify-between gap-2">
        <h2 className="section-title">Notes</h2>
        <Segmented ariaLabel="Page view" onChange={(v) => change({ view: v })} options={VIEW_OPTIONS} showLabels value={view} />
      </div>
      {shown.length === 0 && (
        <div className="empty-state">
          <p className="font-medium">Nothing written for this concept yet.</p>
          <p className="text-sm text-muted-foreground">Claude adds blocks as you learn it, or add one yourself.</p>
        </div>
      )}
      {shown.map((s, i) => (
        <SectionBlock
          first={i === 0}
          key={`${s.id}:${epochs[s.id] ?? 0}`}
          last={i === shown.length - 1}
          onDelete={() => remove(s.id)}
          onField={(field, value) => setField(s.id, field, value)}
          onMove={(by) => reorder(s.id, by)}
          section={s}
          view={view}
        />
      ))}
      {view === "edit" && <AddSection concept={concept} />}
    </section>
  );
}
