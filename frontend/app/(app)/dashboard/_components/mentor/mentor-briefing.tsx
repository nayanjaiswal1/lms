import Link from "next/link";
import { CalendarClock, ClipboardCheck, MessageCircleQuestion, UserRound, Video } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import { Skeleton } from "@/components/ui/skeleton";
import type { MentorSession } from "@/lib/server/sessions";
import { formatSessionTimeSpan } from "@/lib/sessions/format";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import {
  atRiskStudents,
  loadBatchPulse,
  loadGradingQueue,
  loadMentorBatches,
  loadMentorSessions,
  loadMentorTickets,
} from "./mentor-data";
import type { MentorScope } from "./mentor-data";

const MINUTE_MS = 60 * 1000;
// Join turns primary this close to the start, as on the session card's call link.
const JOIN_SOON_MINUTES = 15;

interface Counter {
  key: string;
  /** Plural label on the tile; `one` is the singular used in the summary sentence. */
  label: string;
  one: string;
  value: number;
  icon: LucideIcon;
  anchor: string;
}

function startsIn(session: MentorSession): string {
  const minutes = Math.round((new Date(session.starts_at).getTime() - Date.now()) / MINUTE_MS);
  if (minutes <= 0) return "Happening now";
  if (minutes < 60) return `Starts in ${minutes} min`;
  const fmt = new Intl.DateTimeFormat(undefined, { weekday: "short", hour: "numeric", minute: "2-digit" });
  return fmt.format(new Date(session.starts_at));
}

function startsSoon(session: MentorSession): boolean {
  return new Date(session.starts_at).getTime() - Date.now() < JOIN_SOON_MINUTES * MINUTE_MS;
}

function todayLabel(): string {
  return new Intl.DateTimeFormat(undefined, { weekday: "long", month: "long", day: "numeric" }).format(new Date());
}

function plural(n: number, one: string, many: string) {
  return `${n} ${n === 1 ? one : many}`;
}

function summary(counters: Counter[]): string {
  const due = counters.filter((c) => c.value > 0);
  if (due.length === 0) return "Nothing is waiting on you. A good day to check in on your students.";
  return `Waiting on you: ${due.map((c) => plural(c.value, c.one, c.label)).join(", ")}.`;
}

function NextSession({ session }: { session: MentorSession }) {
  const soon = startsSoon(session);
  return (
    <div className="flex min-w-0 flex-col gap-3 rounded-lg border border-border bg-background p-4">
      <p className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        <CalendarClock aria-hidden className="h-3.5 w-3.5" />
        Next session · <span className={cn(soon && "text-primary")}>{startsIn(session)}</span>
      </p>
      <div className="min-w-0">
        <Link className="block truncate font-semibold hover:underline" href={ROUTES.session(session.id)}>
          {session.title}
        </Link>
        <p className="truncate text-sm text-muted-foreground">
          {session.student_name ?? session.batch_name ?? "Student"} · {formatSessionTimeSpan(session.starts_at, session.ends_at)}
        </p>
      </div>
      {session.meeting_url && (
        <a
          className={cn(
            "touch-target inline-flex items-center justify-center gap-1.5 rounded-md px-4 text-sm font-medium transition-colors duration-fast ease-smooth",
            soon ? "bg-primary text-primary-foreground hover:bg-primary/90" : "border border-border hover:bg-accent",
          )}
          href={session.meeting_url}
          rel="noopener noreferrer"
          target="_blank"
        >
          <Video aria-hidden className="h-4 w-4" />
          Join call
        </a>
      )}
    </div>
  );
}

// The page's one loud element: today's workload as a sentence plus jump-links, and the next call.
export async function MentorBriefing({ scope }: { scope: MentorScope }) {
  const [sessions, tickets, grading, pulse] = await Promise.all([
    loadMentorSessions(scope.userId),
    loadMentorTickets(scope.userId, scope.canTickets),
    loadGradingQueue(scope.canGrade),
    loadBatchPulse(scope.canListBatches, scope.canResults),
  ]);
  const batches = await loadMentorBatches(scope.canListBatches);
  const unresolved = batches.reduce((n, b) => n + b.unresolved_count, 0);

  const counters: Counter[] = [
    tickets && { key: "reply", label: "questions", one: "question", value: tickets.mine.length + tickets.unclaimed.length + unresolved, icon: MessageCircleQuestion, anchor: "#inbox" },
    sessions && { key: "outcome", label: "sessions to close out", one: "session to close out", value: sessions.needsOutcome.length, icon: CalendarClock, anchor: "#sessions" },
    grading && { key: "grade", label: "attempts to grade", one: "attempt to grade", value: grading.total, icon: ClipboardCheck, anchor: "#grading" },
    scope.canResults && { key: "students", label: "students off track", one: "student off track", value: atRiskStudents(pulse).length, icon: UserRound, anchor: "#students" },
  ].filter((c): c is Counter => Boolean(c));
  const next = sessions?.upcoming[0];
  const today = todayLabel();

  return (
    <section aria-labelledby="mentor-briefing" className="card-raised grid gap-5 lg:grid-cols-[minmax(0,1fr)_20rem]">
      <div className="flex min-w-0 flex-col gap-4">
        <div className="flex flex-col gap-1">
          <p className="text-sm text-muted-foreground">{today}</p>
          <h2 className="text-lg font-semibold text-balance" id="mentor-briefing">{summary(counters)}</h2>
        </div>
        <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {counters.map(({ key, label, value, icon: Icon, anchor }) => (
            <li key={key}>
              <a
                className={cn(
                  "flex h-full flex-col gap-1 rounded-lg border p-3 transition-colors duration-fast ease-smooth hover:bg-accent",
                  value > 0 ? "border-primary/30 bg-primary/5" : "border-border",
                )}
                href={anchor}
              >
                <span className="flex items-center gap-1.5 text-2xl font-bold tabular-nums">
                  <Icon aria-hidden className={cn("h-4 w-4", value > 0 ? "text-primary" : "text-muted-foreground")} />
                  {value}
                </span>
                <span className="text-xs text-muted-foreground">{label}</span>
              </a>
            </li>
          ))}
        </ul>
      </div>
      {next ? (
        <NextSession session={next} />
      ) : (
        sessions && (
          <div className="flex flex-col justify-center gap-1 rounded-lg border border-dashed border-border p-4 text-sm">
            <p className="font-medium">No sessions booked</p>
            <p className="text-muted-foreground">Your next call shows here with a join button.</p>
          </div>
        )
      )}
    </section>
  );
}

export function MentorBriefingSkeleton() {
  return <Skeleton className="h-48 rounded-xl" />;
}
