import Link from "next/link"
import { ArrowRight, CircleCheck, Clock, Star } from "lucide-react"
import { Button } from "@/components/ui/button"
import { DurationChip } from "@/components/shared/duration-chip"
import type { Course } from "@/lib/server/courses"
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants"
import { cn } from "@/lib/utils"
import ROUTES from "@/lib/routes"

const TAG_COUNT = 3
// More lessons than this are bucketed so each segment stays wide enough to read.
const SEGMENT_CAP = 12

// Rows rise in turn. Hover waits for the 500 ms long-hover; keyboard focus opens at once, so it starts at 0.
// Literal strings: Tailwind only generates class names it can see whole.
const STAGGER = [
  "group-hover:delay-500 group-focus-within:delay-0",
  "group-hover:delay-575 group-focus-within:delay-75",
  "group-hover:delay-650 group-focus-within:delay-150",
  "group-hover:delay-725 group-focus-within:delay-225",
  "group-hover:delay-800 group-focus-within:delay-300",
] as const

const reveal = (step: number) =>
  cn(
    "shrink-0 translate-y-2 opacity-0 transition-[opacity,transform] duration-normal ease-smooth motion-reduce:translate-y-0 motion-reduce:transition-none",
    "group-focus-within:translate-y-0 group-focus-within:opacity-100 group-hover:translate-y-0 group-hover:opacity-100",
    STAGGER[step],
  )

interface CourseCardHoverPanelProps {
  course: Course
  progress?: { completed: number; total: number }
  progressPct?: number
}

/**
 * The enrolled card's long-hover panel (Netflix-style). Lives inside the card, so it must sit under a `group`
 * ancestor. visibility (not pointer-events) hides it, so clicks reach the card until the panel has appeared.
 * Every row is `shrink-0` except the description, the one region that clips (with a fade) when space runs out.
 */
export function CourseCardHoverPanel({ course, progress, progressPct }: CourseCardHoverPanelProps) {
  const pct = Math.min(Math.max(Math.round(progressPct ?? 0), 0), 100)
  const done = pct === 100
  const ctaLabel = pct === 0 ? COPY.START_LABEL : done ? COPY.REVIEW_LABEL : COPY.CONTINUE_LABEL
  const segments = progress ? Math.min(progress.total, SEGMENT_CAP) : 0
  const filled = progress && progress.total <= SEGMENT_CAP ? progress.completed : Math.round((pct / 100) * segments)

  return (
    <div className="invisible absolute inset-x-0 bottom-0 z-raised flex h-3/4 flex-col gap-1.5 bg-card p-3 opacity-0 transition-[opacity,visibility] duration-slow ease-smooth before:pointer-events-none before:absolute before:inset-x-0 before:bottom-full before:h-6 before:bg-gradient-to-t before:from-card before:to-transparent group-focus-within:visible group-focus-within:opacity-100 group-hover:visible group-hover:opacity-100 group-hover:delay-500 motion-reduce:transition-none">
      <div className={cn("flex items-start gap-3", reveal(0))}>
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold leading-snug text-foreground">{course.title}</p>
          {course.instructor_name && (
            <p className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
              <span
                aria-hidden
                className="flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold leading-none text-primary"
              >
                {course.instructor_name.trim().charAt(0).toUpperCase()}
              </span>
              <span className="truncate">{COPY.instructorLabel(course.instructor_name)}</span>
            </p>
          )}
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
        <div className={cn("flex items-center gap-2", reveal(1))}>
          {/* Lesson strip wipes in from the left once its row has risen. */}
          <div
            aria-hidden
            className="flex flex-1 origin-left scale-x-0 gap-0.5 transition-transform duration-slow ease-smooth group-focus-within:scale-x-100 group-focus-within:delay-150 group-hover:scale-x-100 group-hover:delay-700 motion-reduce:scale-x-100 motion-reduce:transition-none"
          >
            {Array.from({ length: segments }, (_, i) => (
              <span
                className={cn(
                  "h-1.5 flex-1 rounded-full",
                  i < filled ? (done ? "bg-success" : "bg-primary") : "bg-muted",
                )}
                key={i}
              />
            ))}
          </div>
          <span
            className={cn("flex shrink-0 items-center gap-1 text-xs", done ? "text-success" : "text-muted-foreground")}
          >
            {done && <CircleCheck aria-hidden className="h-3.5 w-3.5" />}
            {done ? COPY.COMPLETED_LABEL : COPY.progressLabel(progress.completed, progress.total)}
          </span>
        </div>
      )}

      <div
        className={cn(
          "flex items-center gap-3 overflow-hidden whitespace-nowrap text-xs text-muted-foreground",
          reveal(2),
        )}
      >
        {course.estimated_hours && (
          <span className="flex shrink-0 items-center gap-1">
            <Clock aria-hidden className="h-3.5 w-3.5" />
            {course.estimated_hours}h
          </span>
        )}
        <DurationChip days={course.duration_days} />
        {course.avg_rating !== null && (
          <span className="flex shrink-0 items-center gap-1">
            <Star aria-hidden className="h-3.5 w-3.5 fill-primary text-primary" />
            <span className="font-semibold text-foreground">{course.avg_rating.toFixed(1)}</span>
            <span aria-label={`${course.review_count} reviews`}>({course.review_count})</span>
          </span>
        )}
      </div>

      {/* The one flexible region: takes what is left and fades out at the bottom instead of collapsing. */}
      <div className={cn("min-h-0 flex-1 overflow-hidden mask-b-from-60%", reveal(3), "shrink")}>
        <p className="text-xs leading-relaxed text-muted-foreground">
          {course.description?.trim() || COPY.basicDescription(course.difficulty, course.tags)}
        </p>
        {course.tags.length > 0 && (
          <p className="mt-1 flex flex-wrap gap-x-2 text-xs font-medium text-foreground/70">
            {course.tags.slice(0, TAG_COUNT).map((tag) => (
              <span key={tag}>#{tag}</span>
            ))}
          </p>
        )}
      </div>

      <div className={cn("flex gap-2", reveal(4))}>
        <Button asChild className="group/cta flex-1" size="sm">
          <Link href={ROUTES.courseLearn(course.slug)}>
            {ctaLabel}
            <ArrowRight
              aria-hidden
              className="h-3.5 w-3.5 transition-transform duration-fast ease-smooth group-hover/cta:translate-x-0.5 motion-reduce:transition-none"
            />
          </Link>
        </Button>
        <Button asChild className="flex-1" size="sm" variant="outline">
          <Link href={ROUTES.course(course.slug)}>{COPY.DETAILS_LABEL}</Link>
        </Button>
      </div>
    </div>
  )
}
