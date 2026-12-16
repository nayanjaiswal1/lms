"use client";

import { useState } from "react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { toast } from "sonner";
import { saveNotebookPrefsAction } from "@/app/(app)/learning/(hub)/subjects/actions";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import { NOTEBOOK_GROUPS, NOTEBOOK_VIEWS, type NotebookPrefs } from "@/lib/learning/notebook";

function newSaver(initial: NotebookPrefs) {
  let held = initial;
  return new DebouncedSaver<NotebookPrefs>(
    async (changes) => {
      const next = { ...held, ...changes };
      const result = await saveNotebookPrefsAction(next);
      if (result.ok) held = next;
      return result;
    },
    { onError: (message) => toast.error(message) },
  );
}

export function useNotebookPrefs(saved: NotebookPrefs) {
  const [urlView, setUrlView] = useQueryState("view", parseAsStringLiteral(NOTEBOOK_VIEWS));
  const [urlGroup, setUrlGroup] = useQueryState("group", parseAsStringLiteral(NOTEBOOK_GROUPS));
  const [saver] = useState(() => newSaver(saved));
  const current: NotebookPrefs = { view: urlView ?? saved.view, group: urlGroup ?? saved.group };

  function change(next: Partial<NotebookPrefs>) {
    if (next.view) void setUrlView(next.view);
    if (next.group) void setUrlGroup(next.group);
    saver.queue(next, saved);
  }
  return { ...current, change };
}
