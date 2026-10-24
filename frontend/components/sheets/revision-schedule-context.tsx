"use client";

import { createContext, useContext, type ReactNode } from "react";
import { DEFAULT_REVISION_INTERVALS } from "@/lib/constants";

interface RevisionScheduleValue {
  sheetId: string;
  /** Days per revision step for this sheet, e.g. [1, 3, 5, 7]. */
  intervals: number[];
}

const RevisionScheduleContext = createContext<RevisionScheduleValue | null>(null);

// The sheet's revision schedule, provided once by the sheet page so list rows,
// table cells and the revision panel all read the same schedule without it
// being threaded through every component in between.
export function RevisionScheduleProvider({
  sheetId,
  intervals,
  children,
}: RevisionScheduleValue & { children: ReactNode }) {
  const schedule = intervals?.length ? intervals : [...DEFAULT_REVISION_INTERVALS];
  return <RevisionScheduleContext.Provider value={{ sheetId, intervals: schedule }}>{children}</RevisionScheduleContext.Provider>;
}

export function useRevisionSchedule(): RevisionScheduleValue {
  const value = useContext(RevisionScheduleContext);
  if (!value) throw new Error("useRevisionSchedule must be used inside <RevisionScheduleProvider>");
  return value;
}
