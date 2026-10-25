import { requireAnyPermission } from "@/lib/server/permissions";
import { ACCESS } from "@/lib/auth/permission-codes";
import type { Metadata } from "next";
import { listEventsAction } from "@/lib/server/calendar";
import { getCurrentUser } from "@/lib/server/auth";
import { CalendarGrid } from "@/app/(app)/calendar/calendar-grid";
import { isoDateParam, rangeForView } from "@/app/(app)/calendar/calendar-math";
import { CALENDAR_VIEW } from "@/lib/calendar/types";
import { getFeatureConfig } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import { CalendarHeader } from "@/app/(app)/calendar/calendar-header";
import type { CalendarView } from "@/lib/calendar/types";
import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Calendar",
  description: "Time-blocking calendar for scheduling tasks, events, mentor sessions, and more.",
};

interface CalendarPageProps {
  searchParams: Promise<{ view?: string; date?: string; tab?: string; when?: string }>;
}

const VALID_VIEWS = new Set<string>(Object.values(CALENDAR_VIEW));

// Outside the component so the render stays pure (react-hooks/purity).
function parseAnchor(date?: string): Date {
  return date && !Number.isNaN(Date.parse(date)) ? new Date(date) : new Date();
}

export default async function CalendarPage({ searchParams }: CalendarPageProps) {
  await requireAnyPermission(ACCESS.CALENDAR);
  const params = await searchParams;
  const view: CalendarView = VALID_VIEWS.has(params.view ?? "") ? (params.view as CalendarView) : CALENDAR_VIEW.MONTH;
  const anchor = parseAnchor(params.date);

  const { from, to } = rangeForView(view, anchor);
  const [eventsResult, currentUser, features] = await Promise.all([
    listEventsAction(isoDateParam(from), isoDateParam(to)),
    getCurrentUser(),
    getFeatureConfig(),
  ]);
  const showSessions =
    features.orgFeatures.includes(FEATURES.SESSION_BOOKING) &&
    features.entitlements.includes(FEATURES.SESSION_BOOKING);

  // Old `?tab=sessions` links: the tab is a path segment now.
  if (showSessions && params.tab === "sessions") redirect(params.when === "past" ? `${ROUTES.CALENDAR_SESSIONS}?when=past` : ROUTES.CALENDAR_SESSIONS);

  return (
    <main className="page-container">
      <CalendarHeader active="calendar" showSessions={showSessions} />
      <CalendarGrid
        currentUserId={currentUser?.id ?? ""}
        initialAnchor={anchor.toISOString()}
        initialError={eventsResult.error}
        initialEvents={eventsResult.data ?? []}
        initialView={view}
      />
    </main>
  );
}
