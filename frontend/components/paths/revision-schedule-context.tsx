"use client";

import { createContext, useContext, type ReactNode } from "react";
import { DEFAULT_REVISION_INTERVALS } from "@/lib/constants";

interface RevisionScheduleValue {
  pathId: string;
  /** Days per revision step for this path, e.g. [1, 3, 5, 7]. */
  intervals: number[];
}

const RevisionScheduleContext = createContext<RevisionScheduleValue | null>(null);

// The path's revision schedule, provided once by the path page so list rows,
// table cells and the revision panel all read the same schedule without it
// being threaded through every component in between.
export function RevisionScheduleProvider({
  pathId,
  intervals,
  children,
}: RevisionScheduleValue & { children: ReactNode }) {
  const schedule = intervals?.length ? intervals : [...DEFAULT_REVISION_INTERVALS];
  return <RevisionScheduleContext.Provider value={{ pathId, intervals: schedule }}>{children}</RevisionScheduleContext.Provider>;
}

export function useRevisionSchedule(): RevisionScheduleValue {
  const value = useContext(RevisionScheduleContext);
  if (!value) throw new Error("useRevisionSchedule must be used inside <RevisionScheduleProvider>");
  return value;
}
