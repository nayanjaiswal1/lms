import Link from "next/link";
import { CalendarClock, History, Wallet } from "lucide-react";

import { getBookingConfig, listSessions } from "@/lib/server/sessions";
import { SessionCard } from "@/components/sessions/session-card";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

export type SessionsWhen = "upcoming" | "past";

interface SessionsSectionProps {
  currentUserId: string;
  when: SessionsWhen;
}

const EMPTY = {
  upcoming: { Icon: CalendarClock, text: "No upcoming sessions.", hint: "Book a mentor from their profile to get started." },
  past: { Icon: History, text: "No past sessions yet.", hint: "Completed and cancelled sessions show up here." },
} as const;

// Upcoming/past mentor sessions. Rendered on /calendar — callers gate on SESSION_BOOKING.
export async function SessionsSection({ currentUserId, when }: SessionsSectionProps) {
  const [{ config, balance }, upcoming, past] = await Promise.all([
    getBookingConfig(),
    listSessions("upcoming"),
    listSessions("past"),
  ]);
  const lists = { upcoming, past };
  const sessions = lists[when];
  const { Icon, text, hint } = EMPTY[when];

  return (
    <section className="flex flex-col gap-6" id="sessions">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <nav aria-label="Session filter" className="flex w-full rounded-lg bg-muted p-1 sm:w-auto">
          {(["upcoming", "past"] as const).map((key) => (
            <Link
              aria-current={key === when ? "page" : undefined}
              className={cn(
                "touch-target-dense flex flex-1 items-center justify-center gap-2 rounded-md px-4 text-sm font-medium capitalize transition-colors duration-fast ease-smooth lg:h-8",
                key === when ? "bg-background text-foreground shadow-raised" : "text-muted-foreground hover:text-foreground",
              )}
              href={`${ROUTES.CALENDAR}?tab=sessions&when=${key}`}
              key={key}
              scroll={false}
            >
              {key}
              <span className="rounded-sm bg-muted px-1.5 text-xs tabular-nums text-muted-foreground">{lists[key].length}</span>
            </Link>
          ))}
        </nav>
        {config.require_credits && (
          <Link
            className="touch-target flex items-center gap-1.5 rounded-md border border-border bg-card px-3 text-sm font-medium text-foreground transition-colors hover:bg-accent"
            href={ROUTES.SESSION_CREDITS}
          >
            <Wallet aria-hidden className="h-4 w-4 text-primary" />
            {balance} credit{balance === 1 ? "" : "s"}
          </Link>
        )}
      </div>

      {sessions.length === 0 ? (
        <div className="empty-state card-base">
          <Icon aria-hidden className="empty-state-icon" />
          <div className="flex flex-col gap-1">
            <p className="font-medium text-foreground">{text}</p>
            <p className="text-sm">{hint}</p>
          </div>
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          {sessions.map((session) => (
            <SessionCard key={session.id} session={session} viewerIsMentor={session.mentor_id === currentUserId} />
          ))}
        </div>
      )}
    </section>
  );
}
