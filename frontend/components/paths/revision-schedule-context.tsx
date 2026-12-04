"use client";

import { createContext, useContext, type ReactNode } from "react";
import { DEFAULT_REVISION_INTERVALS } from "@/lib/constants";

interface RevisionScheduleValue {
  pathId: string;
  intervals: number[];
}

const RevisionScheduleContext = createContext<RevisionScheduleValue | null>(null);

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
