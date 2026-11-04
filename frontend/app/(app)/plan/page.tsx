import type { Metadata } from "next";
import { getDayPlanAction, getPlanInboxAction } from "@/lib/server/whatnow";
import { getTodayItems } from "@/lib/server/paths";
import { PlanDayApp } from "@/components/whatnow/plan-day-app";
import { WhatNowSwitch } from "@/components/whatnow/whatnow-switch";
import { isoDateParam } from "@/lib/whatnow/day-math";
import { TimeBlockingGuide } from "@/app/(app)/plan/time-blocking-guide";

export const metadata: Metadata = {
  title: "Plan Day",
  description: "Rank what matters, then block time for it.",
};

interface PlanPageProps {
  searchParams: Promise<{ date?: string }>;
}

// Outside the component so the render stays pure (react-hooks/purity).
// Parse ?date= as *local* midnight — bare "YYYY-MM-DD" in `new Date()` is UTC
// midnight, which lands on the previous local day in negative UTC offsets.
function parseAnchor(date?: string): Date {
  return date && !Number.isNaN(Date.parse(`${date}T00:00:00`))
    ? new Date(`${date}T00:00:00`)
    : new Date();
}

export default async function PlanPage({ searchParams }: PlanPageProps) {
  const params = await searchParams;
  const anchor = parseAnchor(params.date);
  const date = isoDateParam(anchor);

  const [planResult, inboxResult, pathsToday] = await Promise.all([
    getDayPlanAction(date),
    getPlanInboxAction(),
    getTodayItems().catch(() => null),
  ]);

  return (
    <div className="relative">
      <main className="page-container">
        <div className="mb-6 flex flex-col gap-1">
          <h1 className="page-title">Plan Day</h1>
          <p className="page-description">Rank what matters, then block time for it.</p>
        </div>
        <div className="mb-6">
          <TimeBlockingGuide />
        </div>
        <PlanDayApp
          initialDate={date}
          initialDateExplicit={Boolean(params.date)}
          initialError={planResult.error}
          initialInbox={inboxResult.data ?? []}
          pathsToday={pathsToday}
          initialPlan={planResult.data ?? { date, scheduled: [], unscheduled: [] }}
        />
      </main>
      <WhatNowSwitch />
    </div>
  );
}
