"use client";

import { createContext, useContext, useMemo, useState, type ReactNode } from "react";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import { BUDDY_COPY } from "@/lib/constants";
import type { BuddyProgress } from "@/lib/server/paths";

export interface BuddyMark {
  buddyId: string;
  name: string;
  kind: "done" | "here";
  label: string;
}

interface BuddyMarksValue {
  /** The user has accepted buddies to show. */
  available: boolean;
  show: boolean;
  setShow: (next: boolean) => void;
  progress: BuddyProgress[];
  marksFor: (topicTag: string) => BuddyMark[];
  /** One buddy's full progress, for the detail popover. */
  progressOf: (buddyId: string) => BuddyProgress | undefined;
}

const OFF: BuddyMarksValue = { available: false, show: false, setShow: () => undefined, progress: [], marksFor: () => [], progressOf: () => undefined };
const BuddyMarksContext = createContext<BuddyMarksValue>(OFF);

/** Whether to show buddies on the page (saved on the account) and what each buddy finished, read by item rows and the status strip. */
export function BuddyMarksProvider({ progress, saved, children }: { progress: BuddyProgress[]; saved: boolean | null; children: ReactNode }) {
  const [show, setShowState] = useState(saved ?? false);
  const byTag = useMemo(() => {
    const map = new Map<string, BuddyMark[]>();
    const add = (tag: string, mark: BuddyMark) => map.set(tag, [...(map.get(tag) ?? []), mark]);
    for (const p of progress) {
      for (const tag of p.done_tags) add(tag, { buddyId: p.buddy_id, name: p.display_name, kind: "done", label: BUDDY_COPY.doneMark(p.display_name) });
      if (p.next_tag) add(p.next_tag, { buddyId: p.buddy_id, name: p.display_name, kind: "here", label: BUDDY_COPY.hereMark(p.display_name) });
    }
    return map;
  }, [progress]);

  const value = useMemo<BuddyMarksValue>(
    () => ({
      available: progress.length > 0,
      show,
      progress,
      marksFor: (tag) => byTag.get(tag) ?? [],
      progressOf: (id) => progress.find((p) => p.buddy_id === id),
      setShow: (next) => {
        setShowState(next);
        pathPreferencesSaver.queue({ show_buddies: next }, { show_buddies: saved });
      },
    }),
    [byTag, progress, saved, show],
  );
  return <BuddyMarksContext.Provider value={value}>{children}</BuddyMarksContext.Provider>;
}

export function useBuddyMarks(): BuddyMarksValue {
  return useContext(BuddyMarksContext);
}
