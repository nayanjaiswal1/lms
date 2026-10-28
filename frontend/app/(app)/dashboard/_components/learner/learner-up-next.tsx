import Link from "next/link";
import { BookOpen, Brain, CalendarClock, Check, ClipboardCheck, Flame, Map as MapIcon, ListChecks } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { rankNextSteps } from "@/lib/dashboard/learner-next";
import type { NextStep, NextStepKind, WeekActivity } from "@/lib/dashboard/learner-next";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { assessmentHref, loadDueCards, loadEnrollments, loadToday, loadTracks, loadUpcoming, loadWeek } from "./learner-data";

const THEN_LIMIT = 2;

const KIND: Record<NextStepKind, { label: string; icon: LucideIcon }> = {
  assessment: { label: "Assessment", icon: ClipboardCheck },
  event: { label: "On your calendar", icon: CalendarClock },
  review: { label: "Review", icon: Brain },
  course: { label: "Course", icon: BookOpen },
  roadmap: { label: "Roadmap", icon: MapIcon },
  list: { label: "Practice list", icon: ListChecks },
};

const WEEKDAY = new Intl.DateTimeFormat(undefined, { weekday: "narrow", timeZone: "UTC" });
const WEEKDAY_LONG = new Intl.DateTimeFormat(undefined, { weekday: "long", timeZone: "UTC" });

function nowMs(): number {
  return Date.now();
}

function isExternal(href: string) {
  return href.startsWith("http");
}

function StepLink({ step, className, children }: { step: NextStep; className?: string; children: React.ReactNode }) {
  return isExternal(step.href) ? (
    <a className={className} href={step.href} rel="noopener noreferrer" target="_blank">{children}</a>
  ) : (
    <Link className={className} href={step.href}>{children}</Link>
  );
}

function WeekStrip({ week }: { week: WeekActivity }) {
  return (
    <div className="flex flex-col gap-3 rounded-lg border border-border bg-background p-4">
      <p className="flex items-center justify-between gap-2 text-sm">
        <span className="font-medium">This week</span>
        <span className="tabular-nums text-muted-foreground">{week.activeCount} of 7 days</span>
      </p>
      <ol className="grid grid-cols-7 gap-1.5">
        {week.days.map((d, i) => {
          const isToday = i === week.days.length - 1;
          const date = new Date(`${d.date}T00:00:00Z`);
          return (
            <li className="flex flex-col items-center gap-1" key={d.date}>
              <span
                className={cn(
                  "flex h-7 w-7 items-center justify-center rounded-full border",
                  d.active ? "border-primary bg-primary text-primary-foreground" : "border-border",
                  isToday && !d.active && "border-dashed border-primary",
                )}
              >
                {d.active && <Check aria-hidden className="h-3.5 w-3.5" />}
                <span className="sr-only">{`${WEEKDAY_LONG.format(date)}: ${d.active ? "active" : "no activity"}`}</span>
              </span>
              <span aria-hidden className={cn("text-xs", isToday ? "font-semibold text-foreground" : "text-muted-foreground")}>
                {WEEKDAY.format(date)}
              </span>
            </li>
          );
        })}
      </ol>
      <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
        <Flame aria-hidden className={cn("h-3.5 w-3.5", week.streak > 0 && "text-primary")} />
        {week.streak > 1
          ? `${week.streak}-day streak. Keep it going today.`
          : week.streak === 1
            ? "1 day so far. Come back tomorrow to start a streak."
            : "Any lesson, review or problem counts toward today."}
      </p>
    </div>
  );
}

function FirstSteps() {
  const steps = [
    { label: "Create your account", done: true },
    { label: "Enroll in a course or follow a path", done: false },
    { label: "Finish your first module", done: false },
    { label: "Do your first review", done: false },
  ];
  return (
    <div className="flex min-w-0 flex-col gap-4">
      <div className="flex flex-col gap-1">
        <p className="text-sm text-muted-foreground">Getting started · 1 of {steps.length} done</p>
        <h2 className="text-xl font-semibold text-balance" id="learner-up-next">Pick your first course</h2>
      </div>
      <ol className="flex flex-col gap-2 text-sm">
        {steps.map((s) => (
          <li className="flex items-center gap-2" key={s.label}>
            <span
              aria-hidden
              className={cn(
                "flex h-5 w-5 shrink-0 items-center justify-center rounded-full border",
                s.done ? "border-success bg-success text-success-foreground" : "border-border",
              )}
            >
              {s.done && <Check className="h-3 w-3" />}
            </span>
            <span className={cn(s.done && "text-muted-foreground line-through")}>{s.label}</span>
            {s.done && <span className="sr-only">(done)</span>}
          </li>
        ))}
      </ol>
      <div className="flex flex-wrap gap-2">
        <Button asChild><Link href={ROUTES.COURSES_BROWSE}>Browse courses</Link></Button>
        <Button asChild variant="outline"><Link href={ROUTES.PATHS}>Explore paths</Link></Button>
      </div>
    </div>
  );
}

// The page's one loud element: the single next thing to do (deadlines first), two queued after
// it, and the week so far.
export async function LearnerUpNext({ coursesOnly }: { coursesOnly: boolean }) {
  const [enrollments, tracks, dueCards, upcoming, week, today] = await Promise.all([
    loadEnrollments(),
    coursesOnly ? null : loadTracks(),
    coursesOnly ? null : loadDueCards(),
    coursesOnly ? [] : loadUpcoming(),
    coursesOnly ? null : loadWeek(),
    loadToday(),
  ]);

  const steps = rankNextSteps({
    now: nowMs(),
    assessments: upcoming.flatMap((u) => {
      if (u.kind !== "assessment") return [];
      const href = assessmentHref(u.assessment);
      return href ? [{ id: u.assessment.id, title: u.assessment.title, endsAt: u.assessment.ends_at ? Date.parse(u.assessment.ends_at) : null, href }] : [];
    }),
    events: upcoming.flatMap((u) =>
      u.kind === "event" ? [{ id: u.event.id, title: u.event.title, startsAt: Date.parse(u.event.starts_at), href: `${ROUTES.CALENDAR}?event=${u.event.id}` }] : [],
    ),
    dueCards: dueCards?.cards.length ?? 0,
    revisionsDue: tracks?.revisions.reduce((n, r) => n + r.count, 0) ?? 0,
    courses: enrollments.map((e) => ({
      slug: e.course.slug,
      title: e.course.title,
      completed: e.progress.completed,
      total: e.progress.total,
      href: ROUTES.courseLearn(e.course.slug),
    })),
    tracks: (tracks?.rows ?? []).map((r) => ({ key: r.key, kind: r.kind, title: r.title, next: r.next, href: r.continueHref })),
  });
  const [hero, ...rest] = steps;
  const isNew = enrollments.length === 0 && (tracks?.rows.length ?? 0) === 0;
  const dateLabel = new Intl.DateTimeFormat(undefined, { weekday: "long", month: "long", day: "numeric", timeZone: "UTC" }).format(
    new Date(`${today}T00:00:00Z`),
  );

  return (
    <section aria-labelledby="learner-up-next" className="card-raised grid gap-5 lg:grid-cols-[minmax(0,1fr)_18rem]">
      {isNew || !hero ? (
        <FirstSteps />
      ) : (
        <div className="flex min-w-0 flex-col gap-4">
          <p className="text-sm text-muted-foreground">{dateLabel} · Up next</p>
          <div className="flex min-w-0 items-start gap-4">
            <HeroIcon step={hero} />
            <div className="flex min-w-0 flex-col gap-1">
              <span className={cn("text-xs font-medium", hero.urgent ? "text-destructive" : "text-muted-foreground")}>
                {KIND[hero.kind].label} · {hero.why}
              </span>
              <h2 className="text-xl font-semibold text-balance break-words" id="learner-up-next">{hero.title}</h2>
            </div>
          </div>
          <div className="mt-auto flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <Button asChild className="sm:w-auto">
              <StepLink step={hero}>{hero.cta}</StepLink>
            </Button>
            {rest.length > 0 && (
              <ul aria-label="Then" className="flex min-w-0 flex-col gap-1 text-sm sm:items-end">
                {rest.slice(0, THEN_LIMIT).map((s) => (
                  <li className="min-w-0 max-w-full truncate" key={s.key}>
                    <span className="text-muted-foreground">Then </span>
                    <StepLink className="font-medium text-foreground hover:underline" step={s}>{s.title}</StepLink>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      )}
      {week && <WeekStrip week={week} />}
    </section>
  );
}

function HeroIcon({ step }: { step: NextStep }) {
  const Icon = KIND[step.kind].icon;
  return (
    <span
      aria-hidden
      className={cn(
        "flex h-12 w-12 shrink-0 items-center justify-center rounded-xl",
        step.urgent ? "bg-destructive/10 text-destructive" : "bg-primary/10 text-primary",
      )}
    >
      <Icon className="h-6 w-6" />
    </span>
  );
}

export function LearnerUpNextSkeleton() {
  return <Skeleton className="h-56 rounded-xl" />;
}
