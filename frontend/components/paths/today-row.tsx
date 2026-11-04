"use client";

import { useCallback } from "react";
import { AutosaveField } from "@/components/paths/autosave-field";
import { Checkbox } from "@/components/ui/checkbox";
import { LEARNING_COPY } from "@/lib/constants";
import { updateProgressNotesAction } from "@/lib/paths/actions";
import { noteDoc } from "@/lib/paths/learning";

interface TodayRowProps {
  /** Unique on the page (checkbox and note ids). */
  rowId: string;
  topicTag: string;
  title: string;
  /** Where the row belongs, e.g. the path's name in a cross-path list. */
  context?: string;
  cue?: string | null;
  minutes?: number | null;
  skill?: string | null;
  carriedOver: boolean;
  done: boolean;
  /** The item note as one line; null when it is richer than one plain paragraph (so the box never overwrites it). */
  line: string | null;
  onToggle: (done: boolean) => void;
}

/** One planned item: tick it, and once ticked, write the one line that makes it stick. */
export function TodayRow({ rowId, topicTag, title, context, cue, minutes, skill, carriedOver, done, line, onToggle }: TodayRowProps) {
  const saveNote = useCallback((text: string) => updateProgressNotesAction(topicTag, noteDoc(text)), [topicTag]);
  const meta = [context, cue, skill, minutes ? LEARNING_COPY.minutes(minutes) : null].filter(Boolean).join(" · ");

  return (
    <li className="flex flex-col gap-2">
      <div className="flex items-start gap-3">
        <Checkbox aria-labelledby={`${rowId}-title`} checked={done} className="mt-0.5" id={`${rowId}-check`} onCheckedChange={(checked) => onToggle(checked === true)} />
        <div className="min-w-0 flex-1">
          <p className={done ? "text-sm text-muted-foreground line-through" : "text-sm font-medium"} id={`${rowId}-title`}>
            {title}
            {carriedOver && !done && <span className="ml-2 rounded-sm bg-muted px-1.5 py-0.5 text-xs font-normal text-muted-foreground">{LEARNING_COPY.carriedOver}</span>}
          </p>
          {meta && <p className="truncate text-xs text-muted-foreground">{meta}</p>}
        </div>
      </div>
      {done && line !== null && (
        <div className="pl-7">
          <AutosaveField
            failMessage={LEARNING_COPY.noteSaveFailed}
            id={`${rowId}-note`}
            initial={line}
            label={LEARNING_COPY.noteLabel}
            placeholder={LEARNING_COPY.notePlaceholder}
            rows={1}
            save={saveNote}
          />
        </div>
      )}
    </li>
  );
}
