// Pure rules behind the learner dashboard's "Up next" card and week strip, kept free of
// fetching so the ordering can be tested. Dates are epoch ms; days are YYYY-MM-DD in the
// learner's own timezone (what /api/activity returns).

import ROUTES from "@/lib/routes";

const HOUR_MS = 60 * 60 * 1000;
const DAY_MS = 24 * HOUR_MS;
/** A deadline this close outranks everything else. */
const URGENT_DEADLINE_MS = 48 * HOUR_MS;
/** A calendar event this close is the next thing to do. */
const SOON_EVENT_MS = 3 * HOUR_MS;
const WEEK_DAYS = 7;

export type NextStepKind = "assessment" | "event" | "review" | "course" | "roadmap" | "list";

export interface NextStep {
  key: string;
  kind: NextStepKind;
  title: string;
  /** Why this is next, e.g. "Due tomorrow" or "Module 4 of 9". */
  why: string;
  cta: string;
  href: string;
  urgent: boolean;
}

export interface NextStepInput {
  now: number;
  /** Only assessments the learner can still open (href resolved by the caller). */
  assessments: { id: string; title: string; endsAt: number | null; href: string }[];
  events: { id: string; title: string; startsAt: number; href: string }[];
  dueCards: number;
  revisionsDue: number;
  /** Most recently touched first. */
  courses: { slug: string; title: string; completed: number; total: number; href: string }[];
  tracks: { key: string; kind: "roadmap" | "list"; title: string; next: string | null; href: string }[];
}

function dueLabel(endsAt: number, now: number): string {
  const hours = Math.max(0, Math.round((endsAt - now) / HOUR_MS));
  if (hours < 1) return "Due within the hour";
  if (hours < 24) return `Due in ${hours}h`;
  return hours < 48 ? "Due tomorrow" : `Due in ${Math.round(hours / 24)} days`;
}

function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

// Order: hard deadlines, events about to start, reviews due, then work in progress
// (courses, paths), then assessments with no near deadline.
export function rankNextSteps(input: NextStepInput): NextStep[] {
  const { now } = input;
  const open = input.assessments.filter((a) => a.endsAt === null || a.endsAt > now);
  const urgent = open.filter((a) => a.endsAt !== null && a.endsAt - now <= URGENT_DEADLINE_MS);
  const later = open.filter((a) => !urgent.includes(a));
  const steps: NextStep[] = [];

  for (const a of [...urgent].sort((x, y) => (x.endsAt ?? 0) - (y.endsAt ?? 0))) {
    steps.push({ key: `a-${a.id}`, kind: "assessment", title: a.title, why: dueLabel(a.endsAt ?? now, now), cta: "Take assessment", href: a.href, urgent: true });
  }
  for (const e of input.events.filter((ev) => ev.startsAt - now <= SOON_EVENT_MS)) {
    const minutes = Math.round((e.startsAt - now) / 60000);
    steps.push({ key: `e-${e.id}`, kind: "event", title: e.title, why: minutes <= 0 ? "Happening now" : `Starts in ${minutes} min`, cta: "Open", href: e.href, urgent: minutes <= 15 });
  }
  if (input.dueCards + input.revisionsDue > 0) {
    const parts = [
      input.dueCards > 0 && plural(input.dueCards, "card", "cards"),
      input.revisionsDue > 0 && plural(input.revisionsDue, "problem to revise", "problems to revise"),
    ].filter(Boolean);
    steps.push({
      key: "review",
      kind: "review",
      title: "Today's review",
      why: `${parts.join(" and ")} due`,
      cta: "Start review",
      href: input.dueCards > 0 ? ROUTES.REVIEW : ROUTES.PATHS,
      urgent: false,
    });
  }
  for (const c of input.courses.filter((course) => course.total === 0 || course.completed < course.total)) {
    const started = c.completed > 0;
    steps.push({
      key: `c-${c.slug}`,
      kind: "course",
      title: c.title,
      why: c.total > 0 ? `Module ${c.completed + 1} of ${c.total}` : "Not started yet",
      cta: started ? "Resume" : "Start course",
      href: c.href,
      urgent: false,
    });
  }
  for (const t of input.tracks) {
    steps.push({ key: t.key, kind: t.kind, title: t.next ?? t.title, why: t.next ? t.title : "Pick up where you left off", cta: "Continue", href: t.href, urgent: false });
  }
  for (const a of later) {
    steps.push({ key: `a-${a.id}`, kind: "assessment", title: a.title, why: a.endsAt ? dueLabel(a.endsAt, now) : "No due date", cta: "Take assessment", href: a.href, urgent: false });
  }
  return steps;
}

export interface WeekDay {
  date: string;
  active: boolean;
}

export interface WeekActivity {
  days: WeekDay[];
  activeCount: number;
  /** Consecutive active days ending today, or yesterday while today is still open. */
  streak: number;
}

function shiftDay(day: string, delta: number): string {
  return new Date(Date.parse(`${day}T00:00:00Z`) + delta * DAY_MS).toISOString().slice(0, 10);
}

/** The last 7 days ending `today`, plus the live streak. `activeDays` holds YYYY-MM-DD strings. */
export function weekActivity(activeDays: ReadonlySet<string>, today: string): WeekActivity {
  const days = Array.from({ length: WEEK_DAYS }, (_, i) => {
    const date = shiftDay(today, i - (WEEK_DAYS - 1));
    return { date, active: activeDays.has(date) };
  });
  let cursor = activeDays.has(today) ? today : shiftDay(today, -1);
  let streak = 0;
  while (activeDays.has(cursor)) {
    streak += 1;
    cursor = shiftDay(cursor, -1);
  }
  return { days, activeCount: days.filter((d) => d.active).length, streak };
}
