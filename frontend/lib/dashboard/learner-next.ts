import { ENGLISH } from "@/lib/i18n/translate";
import type { Translate } from "@/lib/i18n/translate";
import ROUTES from "@/lib/routes";

const HOUR_MS = 60 * 60 * 1000;
const DAY_MS = 24 * HOUR_MS;
const URGENT_DEADLINE_MS = 48 * HOUR_MS;
const SOON_EVENT_MS = 3 * HOUR_MS;
const WEEK_DAYS = 7;

export type NextStepKind = "assessment" | "event" | "review" | "course" | "roadmap" | "list";

export interface NextStep {
  key: string;
  kind: NextStepKind;
  title: string;
  why: string;
  cta: string;
  href: string;
  urgent: boolean;
}

export interface NextStepInput {
  now: number;
  assessments: { id: string; title: string; endsAt: number | null; href: string }[];
  events: { id: string; title: string; startsAt: number; href: string }[];
  dueCards: number;
  revisionsDue: number;
  courses: { slug: string; title: string; completed: number; total: number; href: string }[];
  tracks: { key: string; kind: "roadmap" | "list"; title: string; next: string | null; href: string }[];
}

function dueLabel(endsAt: number, now: number, t: Translate["t"]): string {
  const hours = Math.max(0, Math.round((endsAt - now) / HOUR_MS));
  if (hours < 1) return t("Due within the hour");
  if (hours < 24) return t("Due in {count}h", { count: hours });
  return hours < 48 ? t("Due tomorrow") : t("Due in {count} days", { count: Math.round(hours / 24) });
}

export function rankNextSteps(input: NextStepInput, { t, plural }: Translate = ENGLISH): NextStep[] {
  const { now } = input;
  const open = input.assessments.filter((a) => a.endsAt === null || a.endsAt > now);
  const urgent = open.filter((a) => a.endsAt !== null && a.endsAt - now <= URGENT_DEADLINE_MS);
  const later = open.filter((a) => !urgent.includes(a));
  const steps: NextStep[] = [];

  for (const a of [...urgent].sort((x, y) => (x.endsAt ?? 0) - (y.endsAt ?? 0))) {
    steps.push({ key: `a-${a.id}`, kind: "assessment", title: a.title, why: dueLabel(a.endsAt ?? now, now, t), cta: t("Take assessment"), href: a.href, urgent: true });
  }
  for (const e of input.events.filter((ev) => ev.startsAt - now <= SOON_EVENT_MS)) {
    const minutes = Math.round((e.startsAt - now) / 60000);
    steps.push({ key: `e-${e.id}`, kind: "event", title: e.title, why: minutes <= 0 ? t("Happening now") : t("Starts in {count} min", { count: minutes }), cta: t("Open"), href: e.href, urgent: minutes <= 15 });
  }
  if (input.dueCards + input.revisionsDue > 0) {
    const parts = [
      input.dueCards > 0 && plural({ one: "{count} card", other: "{count} cards" }, input.dueCards),
      input.revisionsDue > 0 && plural({ one: "{count} problem to revise", other: "{count} problems to revise" }, input.revisionsDue),
    ].filter((part) => part !== false);
    steps.push({
      key: "review",
      kind: "review",
      title: t("Today's review"),
      why: parts.length > 1 ? t("{first} and {second} due", { first: parts[0], second: parts[1] }) : t("{what} due", { what: parts[0] }),
      cta: t("Start review"),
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
      why: c.total > 0 ? t("Module {number} of {total}", { number: c.completed + 1, total: c.total }) : t("Not started yet"),
      cta: started ? t("Resume") : t("Start course"),
      href: c.href,
      urgent: false,
    });
  }
  for (const track of input.tracks) {
    steps.push({ key: track.key, kind: track.kind, title: track.next ?? track.title, why: track.next ? track.title : t("Pick up where you left off"), cta: t("Continue"), href: track.href, urgent: false });
  }
  for (const a of later) {
    steps.push({ key: `a-${a.id}`, kind: "assessment", title: a.title, why: a.endsAt ? dueLabel(a.endsAt, now, t) : t("No due date"), cta: t("Take assessment"), href: a.href, urgent: false });
  }
  return steps;
}

interface WeekDay {
  date: string;
  active: boolean;
}

export interface WeekActivity {
  days: WeekDay[];
  activeCount: number;
  streak: number;
}

function shiftDay(day: string, delta: number): string {
  return new Date(Date.parse(`${day}T00:00:00Z`) + delta * DAY_MS).toISOString().slice(0, 10);
}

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
