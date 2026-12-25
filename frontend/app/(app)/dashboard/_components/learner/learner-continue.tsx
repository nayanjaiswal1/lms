import Link from "next/link";
import type { CSSProperties, ReactNode } from "react";
import { ArrowRight, BookOpen, ListChecks, Map as MapIcon } from "lucide-react";

import type { Translate } from "@/lib/i18n/translate";
import ROUTES from "@/lib/routes";
import type { Enrollment } from "@/lib/server/courses";
import { DashboardEmptyState } from "../empty-state";
import { DashboardSectionHeader } from "../section-header";
import { isOverloaded } from "@/lib/learning-load/load";
import { FocusNote } from "./focus-note";
import { loadEnrollments, loadLearningLoad, loadTracks } from "./learner-data";
import type { TrackRow } from "./learner-data";
import { getI18n } from "@/lib/server/i18n";

const COURSE_LIMIT = 3;

interface RowProps {
  thumb: ReactNode;
  kind: string;
  title: string;
  titleHref: string;
  next: ReactNode;
  meta: string;
  pct: number;
  cta: string;
  ctaHref: string;
}

function linkProps(href: string) {
  return href.startsWith("http") ? { target: "_blank", rel: "noopener noreferrer" } : {};
}

function Row({ thumb, kind, title, titleHref, next, meta, pct, cta, ctaHref }: RowProps) {
  return (
    <li className="flex items-center gap-4 p-4">
      {thumb}
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <Link className="truncate font-medium text-foreground no-underline hover:underline" href={titleHref}>{title}</Link>
        {next && <p className="truncate text-sm">{next}</p>}
        <div className="flex items-center gap-3">
          <span className="progress-track block h-1.5 max-w-48 flex-1">
            <span className="progress-fill block" style={{ "--progress": `${pct}%` } as CSSProperties} />
          </span>
          <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{kind} · {meta}</span>
        </div>
      </div>
      <Link
        className="touch-target flex shrink-0 items-center gap-1 rounded-md px-2 text-sm font-medium text-primary hover:underline"
        href={ctaHref}
        {...linkProps(ctaHref)}
      >
        {cta}
        <ArrowRight aria-hidden className="h-3.5 w-3.5" />
      </Link>
    </li>
  );
}

function CourseThumb({ e }: { e: Enrollment }) {
  return (
    <span aria-hidden className="relative hidden h-12 w-20 shrink-0 overflow-hidden rounded-md border border-border bg-muted sm:block">
      {e.course.cover_url ? (
        // oxlint-disable-next-line @next/next/no-img-element -- dynamic remote cover, no known dimensions (same convention as CourseCard)
        <img alt="" className="h-full w-full object-cover" height={48} loading="lazy" src={e.course.cover_url} width={80} />
      ) : (
        <span className="flex h-full w-full items-center justify-center text-lg font-bold text-primary/50">
          {e.course.title.trim().charAt(0).toUpperCase() || <BookOpen className="h-5 w-5" />}
        </span>
      )}
    </span>
  );
}

function TrackThumb({ row }: { row: TrackRow }) {
  return (
    <span aria-hidden className="hidden h-12 w-20 shrink-0 items-center justify-center rounded-md border border-border bg-muted text-primary sm:flex">
      {row.kind === "roadmap" ? <MapIcon className="h-5 w-5" /> : <ListChecks className="h-5 w-5" />}
    </span>
  );
}

function courseNext(e: Enrollment, t: Translate["t"]): string {
  const { completed, total } = e.progress;
  if (total === 0) return t("Not started yet");
  if (completed >= total) return t("Completed");
  return t("Next: lesson {number} of {total}", { number: completed + 1, total });
}

export async function LearnerContinue({ coursesOnly }: { coursesOnly: boolean }) {
  const { t, rich } = await getI18n();
  const [enrollments, tracks, load] = await Promise.all([loadEnrollments(), coursesOnly ? null : loadTracks(), loadLearningLoad()]);
  const courses = enrollments.filter((e) => !e.completed_at).slice(0, COURSE_LIMIT);
  const rows = tracks?.rows ?? [];

  if (courses.length === 0 && rows.length === 0) {
    if (enrollments.length > 0) {
      return (
        <section aria-labelledby="learner-continue">
          <DashboardSectionHeader id="learner-continue" link={{ href: ROUTES.COURSES, label: t("My courses") }} title={t("Continue learning")} />
          <DashboardEmptyState
            action={{ href: ROUTES.COURSES, label: t("Find your next course") }}
            compact
            icon={BookOpen}
            message={t("You've finished every course you're enrolled in.")}
          />
        </section>
      );
    }
    return null;
  }

  return (
    <section aria-labelledby="learner-continue">
      <DashboardSectionHeader
        id="learner-continue"
        link={[
          { href: ROUTES.COURSES, label: t("My courses") },
          ...(rows.length > 0 ? [{ href: ROUTES.PATHS, label: t("My paths") }] : []),
        ]}
        title={t("Continue learning")}
      />
      {isOverloaded(load) && load.items[0] && <FocusNote count={load.items.length} nearest={load.items[0]} />}
      <ul className="card-base divide-y divide-border p-0">
        {courses.map((e) => (
          <Row
            cta={e.progress.completed > 0 ? t("Resume") : t("Start")}
            ctaHref={ROUTES.courseLearn(e.course.slug)}
            key={e.id}
            kind={t("Course")}
            meta={`${Math.round(e.progress.pct)}%`}
            next={courseNext(e, t)}
            pct={Math.round(e.progress.pct)}
            thumb={<CourseThumb e={e} />}
            title={e.course.title}
            titleHref={ROUTES.courseLearn(e.course.slug)}
          />
        ))}
        {rows.map((r) => (
          <Row
            cta={t("Continue")}
            ctaHref={r.continueHref}
            key={r.key}
            kind={t("Path")}
            meta={r.meta}
            next={r.next && rich("Next: {title}", { title: <span className="font-medium" key="title">{r.next}</span> })}
            pct={r.pct}
            thumb={<TrackThumb row={r} />}
            title={r.title}
            titleHref={r.href}
          />
        ))}
      </ul>
    </section>
  );
}
