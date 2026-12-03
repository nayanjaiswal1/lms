import Link from "next/link";
import { DurationChip } from "@/components/shared/duration-chip";
import { BookOpen, Clock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { Course, EnrollmentProgress } from "@/lib/server/courses";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import ROUTES from "@/lib/routes";

interface CourseRowCardV2Props {
  course: Course;
  progress: EnrollmentProgress;
}

// Horizontal course row: cover on the left, stats + CTA on the right, chips
// along the bottom. The CTA link is stretched over the whole card.
export function CourseRowCardV2({ course, progress }: CourseRowCardV2Props) {
  const started = progress.completed > 0;
  const done = progress.total > 0 && progress.completed >= progress.total;

  return (
    <LastOpenedItem as="article" className="card-interactive relative flex flex-col gap-4 p-4" id={course.id} scope={LAST_OPENED_SCOPE.COURSES}>
      <div className="flex items-start gap-4">
        <div className="relative aspect-[3/4] w-20 shrink-0 overflow-hidden rounded-md bg-muted">
          {course.cover_url ? (
            // oxlint-disable-next-line @next/next/no-img-element -- dynamic remote cover, no known dimensions (same convention as course-card)
            <img alt="" className="absolute inset-0 h-full w-full object-cover" loading="lazy" src={course.cover_url} />
          ) : (
            <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-primary/15 to-muted">
              <span aria-hidden className="text-3xl font-bold text-primary/40">
                {course.title.trim().charAt(0).toUpperCase() || <BookOpen className="h-8 w-8" />}
              </span>
            </div>
          )}
        </div>

        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <h3 className="truncate text-base font-semibold">{course.title}</h3>
          <p className="flex items-center gap-1.5 font-mono text-xs text-muted-foreground">
            <BookOpen aria-hidden className="h-3.5 w-3.5" />
            {progress.completed}/{progress.total} lessons
          </p>
          {course.description && <p className="line-clamp-1 text-sm text-muted-foreground">{course.description}</p>}
        </div>

        <Button asChild className="shrink-0" size="sm">
          <Link
            className="after:absolute after:inset-0 after:content-['']"
            href={ROUTES.courseLearn(course.slug)}
          >
            {done ? "Review" : started ? "Continue" : "Start"}
          </Link>
        </Button>
      </div>

      <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
        <span className={`difficulty-${course.difficulty} rounded-full border px-2 py-0.5 font-medium capitalize`}>
          {course.difficulty}
        </span>
        {course.estimated_hours && (
          <span className="flex items-center gap-1 rounded-full bg-muted px-2 py-0.5">
            <Clock aria-hidden className="h-3 w-3" />
            {course.estimated_hours}h
          </span>
        )}
        <DurationChip className="rounded-full bg-muted px-2 py-0.5" days={course.duration_days} />
        <span className="rounded-full bg-muted px-2 py-0.5">{progress.pct}% complete</span>
      </div>
    </LastOpenedItem>
  );
}
