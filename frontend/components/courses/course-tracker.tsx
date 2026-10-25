"use client";

import { useMemo, type ReactNode } from "react";
import Link from "next/link";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { Button } from "@/components/ui/button";
import { CourseTrackerFilters, COURSE_STATUS_VALUES } from "@/components/courses/course-tracker-filters";
import { CourseModuleRow } from "@/components/courses/course-module-row";
import { CourseProgress } from "@/components/courses/course-progress";
import { GroupAccordion } from "@/components/paths/group-accordion";
import { GroupExpandProvider } from "@/components/paths/group-expand-context";
import { GroupExpandToggle } from "@/components/paths/group-expand-toggle";
import { CourseProgressProvider } from "@/components/courses/course-progress-provider";
import { useOptimisticItems } from "@/components/paths/progress-sync-context";
import { lockedIds, minutesLeft, nextUp, sectionGroups, toTrackerItems, trackerModules } from "@/lib/courses/tracker";
import type { CourseSection, ModuleProgress } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

interface CourseTrackerProps {
  courseId: string;
  slug: string;
  sections: CourseSection[];
  progress: ModuleProgress[];
  enforceSequential: boolean;
  /** The course's title block (title, instructor, description). */
  header: ReactNode;
  /** The thumbnail, top of the right column. */
  cover: ReactNode;
  /** The course details card, in the right column. */
  details: ReactNode;
  /** The rating form, last in the right column. */
  feedback: ReactNode;
  /** The Content / Revision / FAQ tabs, above the filters. */
  tabs: ReactNode;
}

/** The enrolled course page: the paths layout over the course's sections, with ticks that save in batches. */
export function CourseTracker(props: CourseTrackerProps) {
  return (
    <CourseProgressProvider courseId={props.courseId} slug={props.slug}>
      <GroupExpandProvider>
        <Body {...props} />
      </GroupExpandProvider>
    </CourseProgressProvider>
  );
}

function Body({ slug, sections, progress, courseId, enforceSequential, header, cover, details, feedback, tabs }: CourseTrackerProps) {
  const [status] = useQueryState("status", parseAsStringLiteral(COURSE_STATUS_VALUES).withDefault("all"));
  const [type] = useQueryState("type", parseAsString.withDefault("all"));

  const items = useMemo(() => toTrackerItems(courseId, sections, progress), [courseId, sections, progress]);
  const extras = useMemo(() => trackerModules(sections), [sections]);
  const types = useMemo(() => [...new Set(sections.flatMap((s) => s.modules.map((m) => m.type)))], [sections]);

  // the rows apply their own queued ticks; the counts, filter and lock below read the same ticks through `live`
  const live = useOptimisticItems(items);
  const doneIds = useMemo(() => new Set(live.filter((i) => i.status === "done").map((i) => i.id)), [live]);
  const locked = useMemo(() => lockedIds(sections, doneIds, enforceSequential), [sections, doneIds, enforceSequential]);
  const next = nextUp(sections, doneIds, locked);

  const visible = items.filter((item, i) => (status === "all" || live[i].status === status) && (type === "all" || item.metadata?.type === type));
  const groups = useMemo(() => sectionGroups(sections, visible), [sections, visible]);
  const openLabel = groups.find((g) => g.items.some((i) => i.id === next?.id))?.label ?? groups[0]?.label;

  // "Continue" once the learner has finished or opened any lesson, "Start" before that
  const started = doneIds.size > 0 || progress.some((p) => p.status !== "not_started");
  const ctaLabel = started ? "Continue" : "Start";

  // title and the lesson list on the left; the cover, progress and details are one column on the right (below the title on phones)
  return (
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem] lg:gap-x-8">
      <div className="flex min-w-0 flex-col gap-2 lg:col-start-1 lg:row-start-1">{header}</div>

      <aside className="card-base flex flex-col divide-y divide-border p-0 lg:sticky-rail lg:top-20 lg:col-start-2 lg:row-span-2 lg:row-start-1 lg:max-h-[calc(100dvh-6rem)] lg:self-start lg:scrollbar-none lg:overflow-y-auto lg:overscroll-contain">
        {cover}
        <CourseProgress done={doneIds.size} minutesLeft={minutesLeft(sections, doneIds)} total={items.length} />
        {details}
        {next && (
          <div className="p-5">
            <Button asChild className="w-full" size="lg">
              <Link href={ROUTES.courseLearnModule(slug, next.id)} prefetch={false}>
                {ctaLabel} learning
              </Link>
            </Button>
          </div>
        )}
        <div className="p-5">{feedback}</div>
      </aside>

      <div className="flex min-w-0 flex-col gap-5 lg:col-start-1 lg:row-start-2">
        {tabs}
        <div className="flex flex-wrap items-center gap-2">
          <CourseTrackerFilters status={status} type={type} types={types} />
          <GroupExpandToggle />
        </div>

        {groups.length === 0 ? (
          <div className="flex flex-col items-center gap-3 py-6 text-center text-sm text-muted-foreground">
            <p>{items.length === 0 ? "Curriculum coming soon." : "Nothing matches this filter."}</p>
            {items.length > 0 && (
              <Button asChild size="sm" variant="outline">
                <Link href="?" replace scroll={false}>
                  Clear filters
                </Link>
              </Button>
            )}
          </div>
        ) : (
          <GroupAccordion countAtEnd defaultOpen={openLabel ? [openLabel] : []} groups={groups} itemClassName="rounded-none" key={`${status}-${type}`}>
            {(rows) => (
              <ul className="divide-y divide-border">
                {rows.map((item) => {
                  const mod = extras.get(item.id);
                  if (!mod) return null;
                  return (
                    <CourseModuleRow
                      cta={item.id === next?.id ? ctaLabel : undefined}
                      href={ROUTES.courseLearnModule(slug, item.id)}
                      item={item}
                      key={item.id}
                      locked={locked.has(item.id)}
                      module={mod}
                    />
                  );
                })}
              </ul>
            )}
          </GroupAccordion>
        )}
      </div>
    </div>
  );
}
