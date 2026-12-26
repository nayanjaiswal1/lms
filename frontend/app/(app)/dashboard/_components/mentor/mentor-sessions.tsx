import Link from "next/link";
import { CalendarClock } from "lucide-react";

import { SessionCard } from "@/components/sessions/session-card";
import { SessionOutcomeControl } from "@/components/sessions/session-outcome-control";
import { viewerTimeZone } from "@/lib/server/auth";
import { formatSessionRange } from "@/lib/sessions/format";
import ROUTES from "@/lib/routes";
import { DashboardEmptyState } from "../empty-state";
import { DashboardSectionHeader } from "../section-header";
import { loadMentorSessions } from "./mentor-data";

const UPCOMING_LIMIT = 4;

export async function MentorSessions({ userId }: { userId: string }) {
  const [sessions, timeZone] = await Promise.all([loadMentorSessions(userId), viewerTimeZone()]);
  if (!sessions) return null;
  const { upcoming, needsOutcome, hasAvailability } = sessions;

  return (
    <section aria-labelledby="mentor-sessions" className="scroll-mt-24" id="sessions">
      <DashboardSectionHeader id="mentor-sessions" link={{ href: ROUTES.CALENDAR_SESSIONS, label: "All sessions" }} title="Sessions" />
      <div className="flex flex-col gap-3">
        {needsOutcome.map((s) => (
          <div className="card-base flex flex-col gap-3 border-warning/40 p-4 sm:flex-row sm:items-center sm:justify-between" key={s.id}>
            <div className="min-w-0">
              <Link className="block truncate font-medium hover:underline" href={ROUTES.session(s.id)}>{s.title}</Link>
              <p className="truncate text-sm text-muted-foreground">
                {s.student_name ?? s.group_name ?? "Student"} · {formatSessionRange(s.starts_at, s.ends_at, "medium", timeZone)} · how did it go?
              </p>
            </div>
            <SessionOutcomeControl sessionId={s.id} startsAt={s.starts_at} status={s.status} />
          </div>
        ))}
        {upcoming.slice(0, UPCOMING_LIMIT).map((s) => (
          <SessionCard key={s.id} session={s} viewerIsMentor />
        ))}
        {upcoming.length === 0 && needsOutcome.length === 0 && (
          <DashboardEmptyState
            action={hasAvailability ? undefined : { href: ROUTES.SESSION_AVAILABILITY, label: "Add availability" }}
            compact
            icon={CalendarClock}
            message={hasAvailability ? "No upcoming sessions." : "No open slots yet, so students can't book you."}
          />
        )}
      </div>
    </section>
  );
}
