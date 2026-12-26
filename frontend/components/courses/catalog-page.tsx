import { Suspense } from "react";
import Link from "next/link";
import { Archive, BookOpen, Heart, Library, Plus } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { CourseCard } from "@/components/courses/course-card";
import {
  BundleGrid,
  BundleGridSkeleton,
} from "@/components/bundles/bundle-grid";
import {
  CourseFilters,
  filterAndSortCourses,
  hasActiveFilters,
  parseCourseFilters,
  type CourseFilterState,
} from "@/components/courses/course-filters";
import {
  getCourses,
  getEnrollments,
  getWishlistIds,
  type Course,
  type Enrollment,
} from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { COURSE_ENROLLMENT_COPY } from "@/lib/constants";
import type { Translate } from "@/lib/i18n/translate";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { getI18n } from "@/lib/server/i18n";

const CONTINUE_LIMIT = 3;

function catalogSplit(courses: Course[], t: Translate["t"]): string[] {
  const published = courses.filter((c) => c.status === "published");
  const open = published.filter((c) => c.is_public).length;
  const membersOnly = published.length - open;
  const drafts = courses.length - published.length;
  if (membersOnly === 0 && drafts === 0) return [];
  return [
    t("{count} public", { count: open }),
    membersOnly > 0 ? t("{count} members only", { count: membersOnly }) : "",
    drafts > 0 ? t("{count} not published", { count: drafts }) : "",
  ].filter(Boolean);
}

async function ContinueLearning({
  enrollments,
}: {
  enrollments: Promise<Enrollment[]>;
}) {
  const { t } = await getI18n();
  const active = (await enrollments)
    .filter((e) => !e.completed_at && e.progress.pct < 100)
    .sort((a, b) =>
      (b.progress.last_activity_at ?? b.enrolled_at).localeCompare(
        a.progress.last_activity_at ?? a.enrolled_at,
      ),
    )
    .slice(0, CONTINUE_LIMIT);
  if (active.length === 0) return null;

  return (
    <section aria-labelledby="continue-heading" className="mb-8">
      <h2 className="section-title mb-4" id="continue-heading">
        {t("Continue learning")}
      </h2>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {active.map((e) => (
          <CourseCard
            course={e.course}
            enrolled
            key={e.id}
            progress={e.progress}
            progressPct={e.progress.pct}
          />
        ))}
      </div>
    </section>
  );
}

async function CatalogFilters({
  basePath,
  filters,
  catalog,
}: {
  basePath: string;
  filters: CourseFilterState;
  catalog: Promise<Course[]>;
}) {
  const [courses, currency] = await Promise.all([catalog, getPaymentsCurrency()]);
  return <CourseFilters basePath={basePath} currency={currency} filters={filters} courses={courses} />;
}

interface CourseGridProps {
  basePath: string;
  filters: CourseFilterState;
  catalog: Promise<Course[]>;
  enrollments: Promise<Enrollment[]>;
  canManage: boolean;
  canEdit: boolean;
  canViewAnalytics: boolean;
}

async function CourseGrid({
  basePath,
  filters,
  catalog,
  enrollments,
  canManage,
  canEdit,
  canViewAnalytics,
}: CourseGridProps) {
  const { t, plural } = await getI18n();
  const [courses, enrolled, ownCourses, currency, wishlistIds] = await Promise.all([
    catalog,
    enrollments,
    canManage ? getCourses("?role=instructor") : Promise.resolve([]),
    getPaymentsCurrency(),
    getWishlistIds(),
  ]);
  const wishlist = new Set(wishlistIds);

  const enrolledMap = new Map(enrolled.map((e) => [e.course_id, e]));
  const ownedIds = new Set(ownCourses.map((c) => c.id));

  const merged = filterAndSortCourses(
    [
      ...courses,
      ...ownCourses.filter((c) => !courses.some((pc) => pc.id === c.id)),
    ],
    filters,
    new Set(enrolledMap.keys()),
    currency,
  );
  const filtered = hasActiveFilters(filters);

  if (merged.length === 0) {
    return (
      <div className="empty-state">
        <BookOpen aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="text-sm text-muted-foreground">
          {filtered
            ? t("No courses match these filters.")
            : t("No courses are available yet.")}
        </p>
        {filtered ? (
          <Button asChild variant="outline">
            <Link href={basePath}>{t("Clear filters")}</Link>
          </Button>
        ) : (
          canManage && (
            <Button asChild>
              <Link href={ROUTES.COURSE_NEW}>{t("Create your first course")}</Link>
            </Button>
          )
        )}
      </div>
    );
  }

  return (
    <>
      <p
        aria-live="polite"
        className="mb-4 flex flex-wrap items-center gap-x-1.5 text-sm text-muted-foreground"
      >
        <span>
          {plural({ one: "{count} course", other: "{count} courses" }, merged.length)}
          {filters.q && ` ${t("for “{query}”", { query: filters.q })}`}
        </span>
        {catalogSplit(merged, t).map((part) => (
          <span key={part}>· {part}</span>
        ))}
        {filtered && (
          <Link className="text-primary hover:underline" href={basePath}>
            {t("Clear filters")}
          </Link>
        )}
      </p>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {merged.map((course) => {
          const e = enrolledMap.get(course.id);
          return (
            <CourseCard
              canEdit={canEdit}
              canViewAnalytics={canViewAnalytics}
              course={course}
              enrolled={Boolean(e)}
              key={course.id}
              owned={ownedIds.has(course.id)}
              progress={e?.progress}
              progressPct={e?.progress.pct}
              wishlisted={wishlist.has(course.id)}
            />
          );
        })}
      </div>
    </>
  );
}

function CourseGridSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
      {Array.from({ length: 6 }).map((_, i) => (
        <Skeleton className="h-60 rounded-lg" key={i} />
      ))}
    </div>
  );
}

export async function CatalogPage({
  searchParams,
  basePath,
}: {
  searchParams: Promise<Record<string, string | undefined>>;
  basePath: string;
}) {
  const { t } = await getI18n();
  const filters = parseCourseFilters(await searchParams);
  const permissions = await getMyPermissions();
  const canManage = permissions.includes(PERMISSIONS.COURSES.CREATE);
  const canEdit = permissions.includes(PERMISSIONS.COURSES.EDIT);
  const canViewAnalytics = permissions.includes(
    PERMISSIONS.COURSES.VIEW_ANALYTICS,
  );
  const enrollments = getEnrollments();
  const catalog = getCourses();
  const gridKey = JSON.stringify(filters);

  return (
    <div className="page-container">
      <PageHeader
        description={t("Browse the catalog and pick up where you left off.")}
        title={t("Courses")}
      >
        <div className="flex flex-wrap gap-2">
          <Button asChild variant="outline">
            <Link href={`${ROUTES.COURSES}?status=enrolled`}>
              <BookOpen aria-hidden className="me-2 h-4 w-4" />
              {t("My courses")}
            </Link>
          </Button>
          <Button asChild variant="outline">
            <Link href={ROUTES.COURSES_WISHLIST}>
              <Heart aria-hidden className="me-2 h-4 w-4" />
              {t("Wishlist")}
            </Link>
          </Button>
          <Button asChild variant="outline">
            <Link href={ROUTES.COURSES_ARCHIVED}>
              <Archive aria-hidden className="me-2 h-4 w-4" />
              {t(COURSE_ENROLLMENT_COPY.ARCHIVED_LINK)}
            </Link>
          </Button>
          {canManage && (
            <>
              <Button asChild variant="outline">
                <Link href={ROUTES.BUNDLE_NEW}>
                  <Library aria-hidden className="me-2 h-4 w-4" />
                  {t("New bundle")}
                </Link>
              </Button>
              <Button asChild>
                <Link href={ROUTES.COURSE_NEW}>
                  <Plus aria-hidden className="me-2 h-4 w-4" />
                  {t("New course")}
                </Link>
              </Button>
            </>
          )}
        </div>
      </PageHeader>
      <Suspense fallback={null}>
        <ContinueLearning enrollments={enrollments} />
      </Suspense>
      <Suspense fallback={<BundleGridSkeleton />}>
        <BundleGrid canManage={canManage} />
      </Suspense>
      <h2 className="section-title mb-4">{t("All courses")}</h2>
      <Suspense fallback={<CourseFilters basePath={basePath} filters={filters} />}>
        <CatalogFilters basePath={basePath} catalog={catalog} filters={filters} />
      </Suspense>
      <Suspense fallback={<CourseGridSkeleton />} key={gridKey}>
        <CourseGrid
          basePath={basePath}
          catalog={catalog}
          canEdit={canEdit}
          canManage={canManage}
          canViewAnalytics={canViewAnalytics}
          enrollments={enrollments}
          filters={filters}
        />
      </Suspense>
    </div>
  );
}
