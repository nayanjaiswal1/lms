import { useCallback, useState } from "react";
import type { JSONContent } from "@tiptap/react";

/** Which problems have their note editor open under the row, and the notes typed this visit (page data lags the save). */
export function useRowNotes() {
  const [state, setState] = useState<{ open: ReadonlySet<string>; edited: Readonly<Record<string, JSONContent>> }>({ open: new Set(), edited: {} });
  const toggle = useCallback(
    (topicTag: string) =>
      setState((s) => {
        const open = new Set(s.open);
        if (!open.delete(topicTag)) open.add(topicTag);
        return { ...s, open };
      }),
    [],
  );
  const setNote = useCallback((topicTag: string, note: JSONContent) => setState((s) => ({ ...s, edited: { ...s.edited, [topicTag]: note } })), []);
  return { open: state.open, edited: state.edited, toggle, setNote };
}
