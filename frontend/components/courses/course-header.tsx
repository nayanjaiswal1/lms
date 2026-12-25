import type { ReactNode } from "react";
import Link from "next/link";
import { CalendarDays, Clock, GraduationCap, Library, Star } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ExpandableText } from "@nayanjaiswal1/kit/ui/expandable-text";
import { MetaChip } from "@nayanjaiswal1/kit/ui/meta-chip";
import { formatDuration as formatDays } from "@/lib/paths/duration";
import { courseDurationLabel } from "@/lib/courses/tracker";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

interface CourseHeaderProps {
  course: CourseDetailForViewer;
  currency: string;
  actions?: ReactNode;
}

const DIFFICULTY_TEXT_CLASS: Record<string, string> = {
  beginner: "text-success",
  intermediate: "text-warning",
  advanced: "text-destructive",
};

export async function CourseHeader({ course, currency, actions }: CourseHeaderProps) {
  const { t, text, plural, intlLocale } = await getI18n();
  const totalMinutes = course.sections.flatMap((s) => s.modules).reduce((sum, m) => sum + (m.estimated_minutes ?? 0), 0);
  const content = courseDurationLabel(course.estimated_hours, totalMinutes, t);

  return (
    <>
      <div className="flex items-start justify-between gap-2">
        <h1 className="page-title">{course.title}</h1>
        {actions && <div className="-my-2 shrink-0">{actions}</div>}
      </div>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground empty:hidden">
        {course.instructor_name && <span>{t("By {name}", { name: course.instructor_name })}</span>}
        {course.avg_rating !== null && (
          <span className="flex items-center gap-1">
            <Star aria-hidden className="h-3.5 w-3.5 fill-primary text-primary" />
            <span className="font-semibold text-foreground">{course.avg_rating.toFixed(1)}</span>
            <span>
              ({plural({ one: "{count} review", other: "{count} reviews" }, course.review_count)})
            </span>
          </span>
        )}
      </div>

      <div className="flex flex-wrap items-center gap-2 py-1">
        {!course.is_enrolled && <MetaChip>{course.is_free ? t("Free") : formatMoney(course.price_cents, currency, intlLocale)}</MetaChip>}
        <MetaChip className={`capitalize ${DIFFICULTY_TEXT_CLASS[course.difficulty] ?? ""}`} icon={GraduationCap}>
          {text(course.difficulty)}
        </MetaChip>
        <MetaChip icon={Clock}>{content}</MetaChip>
        {course.duration_days ? <MetaChip icon={CalendarDays}>{formatDays(course.duration_days, { plural })}</MetaChip> : null}
        {course.tags.map((tag) => (
          <MetaChip key={tag}>{tag}</MetaChip>
        ))}
      </div>

      <ExpandableText
        className="max-w-3xl text-sm text-muted-foreground"
        text={course.description ?? t("No description yet — see the curriculum below for what this course covers.")}
      />

      {(course.bundles ?? []).length > 0 && (
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Library aria-hidden className="h-4 w-4 shrink-0" />
          <span>{t("Part of")}</span>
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
