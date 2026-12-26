"use client";

import Link from "next/link";
import { ArrowRight, CircleCheck, Clock, Star } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseCardCover } from "@/components/courses/course-card-cover";
import { DifficultyPill } from "@/components/courses/difficulty-pill";
import { DurationChip } from "@/components/shared/duration-chip";
import type { Course } from "@/lib/server/courses";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";
import { formatHours } from "@/lib/courses/tracker";
import { useI18n } from "@/lib/i18n/context";

const SEGMENT_CAP = 12;

interface CourseCardHoverPanelProps {
  course: Course;
  progress?: { completed: number; total: number };
  progressPct?: number;
}

export function CourseCardHoverPanel({
  course,
  progress,
  progressPct,
}: CourseCardHoverPanelProps) {
  const { t, text, plural } = useI18n();
  const pct = Math.min(Math.max(Math.round(progressPct ?? 0), 0), 100);
  const done = pct === 100;
  const ctaLabel =
    pct === 0
      ? t(COPY.START_LABEL)
      : done
        ? t(COPY.REVIEW_LABEL)
        : t(COPY.CONTINUE_LABEL);
  const segments = progress ? Math.min(progress.total, SEGMENT_CAP) : 0;
  const filled =
    progress && progress.total <= SEGMENT_CAP
      ? progress.completed
      : Math.round((pct / 100) * segments);

  return (
    <>
      <CourseCardCover course={course} />
      <div className="flex flex-col gap-3 p-4">
        <div className="flex items-start gap-3">
          <div className="min-w-0 flex-1">
            <p className="truncate text-base font-semibold leading-snug text-foreground">
              {course.title}
            </p>
          </div>
          {progress && (
            <p
              className={cn(
                "shrink-0 text-xl font-bold leading-none tabular-nums",
                done ? "text-success" : "text-foreground",
              )}
            >
              {pct}%
            </p>
          )}
        </div>

        {progress && segments > 0 && (
          <div className="flex items-center gap-2">
            <div aria-hidden className="flex flex-1 gap-0.5">
              {Array.from({ length: segments }, (_, i) => (
                <span
                  className={cn(
                    "h-1.5 flex-1 rounded-full",
                    i < filled
                      ? done
                        ? "bg-success"
                        : "bg-primary"
                      : "bg-muted",
                  )}
                  key={i}
                />
              ))}
            </div>
            <span
              className={cn(
                "flex shrink-0 items-center gap-1 text-xs",
                done ? "text-success" : "text-muted-foreground",
              )}
            >
              {done && <CircleCheck aria-hidden className="h-3.5 w-3.5" />}
              {done
                ? t(COPY.COMPLETED_LABEL)
                : t(COPY.PROGRESS_LABEL, { done: progress.completed, total: progress.total })}
            </span>
          </div>
        )}

        <div
          className={cn(
            "flex items-center gap-3 overflow-hidden whitespace-nowrap text-xs text-muted-foreground",
          )}
        >
          <DifficultyPill difficulty={course.difficulty} />
          {course.estimated_hours && (
            <span className="flex shrink-0 items-center gap-1">
              <Clock aria-hidden className="h-3.5 w-3.5" />
              {formatHours(course.estimated_hours, t)}
            </span>
          )}
          <DurationChip days={course.duration_days} />
          {course.avg_rating !== null && (
            <span className="flex shrink-0 items-center gap-1">
              <Star
                aria-hidden
                className="h-3.5 w-3.5 fill-primary text-primary"
              />
              <span className="font-semibold text-foreground">
                {course.avg_rating.toFixed(1)}
              </span>
              <span aria-label={plural({ one: "{count} review", other: "{count} reviews" }, course.review_count)}>
                ({course.review_count})
              </span>
            </span>
          )}
        </div>

        <div>
          <p className="line-clamp-3 text-xs leading-relaxed text-muted-foreground">
            {course.description?.trim() ||
              (course.tags.length > 0
                ? t(COPY.TOPICS_DESCRIPTION, { difficulty: text(course.difficulty), topics: course.tags.slice(0, 3).join(", ") })
                : t(COPY.PLAIN_DESCRIPTION, { difficulty: text(course.difficulty) }))}
          </p>
        </div>

        <div className="flex gap-2">
          <Button asChild className="group/cta flex-1" size="default">
            <Link href={ROUTES.courseLearn(course.slug)}>
              {ctaLabel}
              <ArrowRight
                aria-hidden
                className="h-3.5 w-3.5 transition-transform duration-fast ease-smooth group-hover/cta:translate-x-0.5 motion-reduce:transition-none"
              />
            </Link>
          </Button>
          <Button asChild className="flex-1" size="default" variant="outline">
            <Link href={ROUTES.course(course.slug)}>{t(COPY.DETAILS_LABEL)}</Link>
          </Button>
        </div>
      </div>
    </>
  );
}
