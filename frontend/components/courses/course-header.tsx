import type { ReactNode } from "react";
import Link from "next/link";
import { CalendarDays, Clock, GraduationCap, Library, Star } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { ExpandableText } from "@/components/shared/expandable-text";
import { MetaChip } from "@/components/shared/meta-chip";
import { formatDuration as formatDays } from "@/lib/paths/duration";
import { formatMinutes } from "@/lib/courses/tracker";
import { formatMoney } from "@/lib/money";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

interface CourseHeaderProps {
  course: CourseDetailForViewer;
  currency: string;
  /** Right-aligned control beside the title (the learner's course menu). */
  actions?: ReactNode;
}

const DIFFICULTY_TEXT_CLASS: Record<string, string> = {
  beginner: "text-success",
  intermediate: "text-warning",
  advanced: "text-destructive",
};

/** The course's title block, laid out like a path's: title, chips, description. The price shows only before enrolling. */
export function CourseHeader({ course, currency, actions }: CourseHeaderProps) {
  const totalMinutes = course.sections.flatMap((s) => s.modules).reduce((sum, m) => sum + (m.estimated_minutes ?? 0), 0);
  const content = totalMinutes > 0 ? formatMinutes(totalMinutes) : course.estimated_hours ? `${course.estimated_hours}h` : "Self-paced";

  return (
    <>
      <div className="flex items-start justify-between gap-2">
        <h1 className="page-title">{course.title}</h1>
        {/* Negative margin: the menu's 44px touch target must not make the title row taller than the title. */}
        {actions && <div className="-my-2 shrink-0">{actions}</div>}
      </div>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground empty:hidden">
        {course.instructor_name && <span>By {course.instructor_name}</span>}
        {course.avg_rating !== null && (
          <span className="flex items-center gap-1">
            <Star aria-hidden className="h-3.5 w-3.5 fill-primary text-primary" />
            <span className="font-semibold text-foreground">{course.avg_rating.toFixed(1)}</span>
            <span>
              ({course.review_count} review{course.review_count === 1 ? "" : "s"})
            </span>
          </span>
        )}
      </div>

      <div className="flex flex-wrap items-center gap-2 py-1">
        {!course.is_enrolled && <MetaChip>{course.is_free ? "Free" : formatMoney(course.price_cents, currency)}</MetaChip>}
        <MetaChip className={`capitalize ${DIFFICULTY_TEXT_CLASS[course.difficulty] ?? ""}`} icon={GraduationCap}>
          {course.difficulty}
        </MetaChip>
        <MetaChip icon={Clock}>{content}</MetaChip>
        {course.duration_days ? <MetaChip icon={CalendarDays}>{formatDays(course.duration_days)}</MetaChip> : null}
        {course.tags.map((tag) => (
          <MetaChip key={tag}>{tag}</MetaChip>
        ))}
      </div>

      <ExpandableText
        className="max-w-3xl text-sm text-muted-foreground"
        text={course.description ?? "No description yet — see the curriculum below for what this course covers."}
      />

      {(course.bundles ?? []).length > 0 && (
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Library aria-hidden className="h-4 w-4 shrink-0" />
          <span>Part of</span>
          {course.bundles.map((b) => (
            <Link className="touch-target inline-flex items-center" href={ROUTES.bundle(b.slug)} key={b.id}>
              <Badge variant="outline">{b.title}</Badge>
            </Link>
          ))}
        </div>
      )}
    </>
  );
}
