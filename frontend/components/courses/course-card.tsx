import Link from "next/link";
import type { CSSProperties } from "react";
import { DurationChip } from "@/components/shared/duration-chip";
import { Clock, Star } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { DifficultyPill } from "@/components/courses/difficulty-pill";
import { CourseCardCover } from "@/components/courses/course-card-cover";
import { ExpandableCourseCard } from "@/components/courses/expandable-course-card";
import { CourseCardHoverPanel } from "@/components/courses/course-card-hover-panel";
import { ProgressRing } from "@/components/courses/progress-ring";
import { InstructorHover } from "@/components/courses/instructor-hover";
import { ManageCourseMenu } from "@/components/courses/manage-course-menu";
import { WishlistButton } from "@/components/courses/wishlist-button";
import type { Course } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { cn } from "@/lib/utils";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import ROUTES from "@/lib/routes";
import { formatHours } from "@/lib/courses/tracker";
import { getI18n } from "@/lib/server/i18n";

interface CourseCardProps {
  course: Course;
  enrolled?: boolean;
  owned?: boolean;
  canEdit?: boolean;
  canViewAnalytics?: boolean;
  progressPct?: number;
  progress?: { completed: number; total: number };
  href?: string;
  wishlisted?: boolean;
}

export async function CourseCard({
  course,
  enrolled,
  owned,
  canEdit,
  canViewAnalytics,
  progressPct,
  progress,
  href,
  wishlisted,
}: CourseCardProps) {
  const { t, text, plural, intlLocale } = await getI18n();
  const currency = await getPaymentsCurrency();
  const showProgress = enrolled && progressPct !== undefined;
  const showPrice = !owned && !enrolled;
  const expandable = enrolled && !owned;

  const cardClass = cn(
    "card-interactive relative isolate flex flex-col p-0",
    !expandable && "overflow-hidden",
  );
  const content = (
    <>
      {owned && (
        <div className="absolute end-2 top-2 z-dropdown rounded-md bg-background/80 backdrop-blur-sm">
          <ManageCourseMenu
            canEdit={canEdit ?? false}
            canViewAnalytics={canViewAnalytics ?? false}
            courseSlug={course.slug}
            courseTitle={course.title}
            published={course.status === "published"}
          />
        </div>
      )}
      {showPrice && wishlisted !== undefined && (
        <div className="absolute end-2 top-2 z-dropdown rounded-md bg-background/80 backdrop-blur-sm">
          <WishlistButton courseId={course.id} initial={wishlisted} />
        </div>
      )}
      <CourseCardCover course={course} />

      <div className="flex flex-1 flex-col gap-1.5 p-4">
        <div className="flex flex-wrap items-center gap-1.5 empty:hidden">
          {owned && course.status !== "published" && (
            <Badge className="capitalize" variant="outline">
              {text(course.status)}
            </Badge>
          )}
          {course.status === "published" && !course.is_public && (
            <Badge variant="outline">{t("Members only")}</Badge>
          )}
        </div>
        <Link
          className="line-clamp-2 text-base font-semibold leading-snug text-foreground no-underline after:absolute after:inset-0 after:content-['']"
          href={
            href ??
            (enrolled
              ? ROUTES.courseLearn(course.slug)
              : ROUTES.course(course.slug))
          }
        >
          {course.title}
        </Link>

        {(course.instructor_name ||
          course.estimated_hours ||
          course.duration_days ||
          showProgress ||
          showPrice) && (
          <p className="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs text-muted-foreground">
            {course.instructor_name && (
              <InstructorHover
                instructor={course.instructor}
                name={course.instructor_name}
              />
            )}
            {course.instructor_name && course.estimated_hours && (
              <span aria-hidden>·</span>
            )}
            {course.estimated_hours && (
              <span className="flex shrink-0 items-center gap-1">
                <Clock aria-hidden className="h-3.5 w-3.5" />
                {formatHours(course.estimated_hours, t)}
              </span>
            )}
            <DurationChip days={course.duration_days} />
            {showPrice && (
              <span className="ms-auto shrink-0 text-sm font-bold text-foreground">
                {course.is_free
                  ? t("Free")
                  : formatMoney(course.price_cents, currency, intlLocale)}
              </span>
            )}
            {showProgress && (
              <ProgressRing
                completed={progress?.completed}
                pct={progressPct}
                total={progress?.total}
              />
            )}
          </p>
        )}

        <div className="flex-1" />

        <div className="flex items-center gap-3 text-xs text-muted-foreground">
          <DifficultyPill difficulty={course.difficulty} />
          {course.avg_rating !== null && (
            <span className="flex items-center gap-1">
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
      </div>

      {showProgress && progressPct > 0 && (
        // eslint-disable jsx-a11y/prefer-tag-over-role -- custom track+fill progress visuals require ARIA progressbar; native <progress> is visually incompatible
        <div
          aria-label={t("{pct}% complete", { pct: progressPct })}
          aria-valuemax={100}
          aria-valuemin={0}
          aria-valuenow={progressPct}
          className="absolute inset-x-px bottom-px h-1.5 overflow-hidden rounded-b-[calc(var(--radius-xl)-2px)] bg-muted"
          role="progressbar"
        >
          <div
            className="h-full bg-primary"
            style={
              {
                "--progress": `${progressPct}%`,
                width: "var(--progress)",
              } as CSSProperties
            }
          />
        </div>
        // eslint-enable jsx-a11y/prefer-tag-over-role
      )}
    </>
  );

  return expandable ? (
    <ExpandableCourseCard
      className={cardClass}
      courseId={course.id}
      popover={
        <CourseCardHoverPanel
          course={course}
          progress={progress}
          progressPct={progressPct}
        />
      }
    >
      {content}
    </ExpandableCourseCard>
  ) : (
    <LastOpenedItem as="article" className={cardClass} id={course.id} scope={LAST_OPENED_SCOPE.COURSES}>
      {content}
    </LastOpenedItem>
  );
}
