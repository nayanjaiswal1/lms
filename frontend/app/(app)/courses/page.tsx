import { redirect } from "next/navigation";
import Link from "next/link";
import { Archive, Heart, LayoutGrid } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CatalogPage } from "@/components/courses/catalog-page";
import { CourseFilters, filterAndSortCourses, hasActiveFilters, parseCourseFilters } from "@/components/courses/course-filters";
import { BrowseMoreCard } from "@/components/courses/browse-more-card";
import { CourseCard } from "@/components/courses/course-card";
import { GuestCatalog } from "@/components/courses/guest-catalog";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { getCourses, getEnrollments } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { COURSE_ENROLLMENT_COPY } from "@/lib/constants";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Courses" };

type SearchParams = Promise<Record<string, string | undefined>>;

const CATALOG_MATCH_LIMIT = 12;

export default function CoursesPage({ searchParams }: { searchParams: SearchParams }) {
  return (
    <ViewerSwitch
      anonymous={<GuestCatalog basePath={ROUTES.COURSES} searchParams={searchParams} title="Courses" />}
      member={<MemberCoursesPage searchParams={searchParams} />}
    />
  );
}

async function MemberCoursesPage({ searchParams }: { searchParams: SearchParams }) {
  const permissions = await getMyPermissions();
  if (permissions.includes(PERMISSIONS.COURSES.CREATE)) {
    return <CatalogPage basePath={ROUTES.COURSES} searchParams={searchParams} />;
  }

  const raw = await searchParams;
  const filters = parseCourseFilters(raw);
  const [enrollments, archivedEnrollments, catalog, currency, catalogMatches] = await Promise.all([
    getEnrollments(),
    getEnrollments({ archived: true }),
    getCourses(),
    getPaymentsCurrency(),
    filters.q ? getCourses(`?q=${encodeURIComponent(filters.q)}&limit=${CATALOG_MATCH_LIMIT}`) : Promise.resolve([]),
  ]);
  if (enrollments.length === 0 && archivedEnrollments.length === 0) redirect(ROUTES.COURSES_BROWSE);

  const enrolledIds = new Set([...enrollments, ...archivedEnrollments].map((e) => e.course_id));
  const notEnrolled = catalog.filter((c) => !enrolledIds.has(c.id));
  const otherMatches = filterAndSortCourses(
    catalogMatches.filter((c) => !enrolledIds.has(c.id)),
    filters,
    enrolledIds,
    currency,
  );
  const byCourse = new Map(enrollments.map((e) => [e.course_id, e]));
  const matched = filterAndSortCourses(
    enrollments.map((e) => e.course),
    filters,
    new Set(byCourse.keys()),
    currency,
  );
  const mine = (
    raw.sort ? matched.map((c) => byCourse.get(c.id)) : enrollments.filter((e) => matched.some((c) => c.id === e.course_id))
  ).filter((e): e is NonNullable<typeof e> => Boolean(e));
  if (!raw.sort) {
    mine.sort((a, b) =>
      (b.progress.last_activity_at ?? b.enrolled_at).localeCompare(a.progress.last_activity_at ?? a.enrolled_at),
    );
  }

  return (
    <div className="page-container">
      <PageHeader description="Courses you are enrolled in." title="My Courses">
        <Button asChild className="border-primary text-primary hover:bg-primary/10" variant="outline">
          <Link href={ROUTES.COURSES_BROWSE}>
            <LayoutGrid aria-hidden className="mr-2 h-4 w-4" />
            Browse Other Courses
          </Link>
        </Button>
        <Button asChild variant="outline">
          <Link href={ROUTES.COURSES_WISHLIST}>
            <Heart aria-hidden className="mr-2 h-4 w-4" />
            Wishlist
          </Link>
        </Button>
        {archivedEnrollments.length > 0 && (
          <Button asChild variant="outline">
            <Link href={ROUTES.COURSES_ARCHIVED}>
              <Archive aria-hidden className="mr-2 h-4 w-4" />
              {COURSE_ENROLLMENT_COPY.ARCHIVED_LINK} ({archivedEnrollments.length})
            </Link>
          </Button>
        )}
      </PageHeader>
      <CourseFilters basePath={ROUTES.COURSES} fields={["difficulty", "sort"]} filters={filters} />
      {mine.length === 0 ? (
        <p className="py-16 text-center text-sm text-muted-foreground">
          No enrolled course matches{hasActiveFilters(filters) ? " these filters" : ""}.
        </p>
      ) : (
        <div className="grid auto-rows-fr gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {mine.map((e) => (
            <CourseCard course={e.course} enrolled key={e.id} progress={e.progress} progressPct={e.progress.pct} />
          ))}
          {!hasActiveFilters(filters) && <BrowseMoreCard courses={notEnrolled} />}
        </div>
      )}
      {otherMatches.length > 0 && (
        <section aria-labelledby="catalog-matches" className="mt-10">
          <div className="mb-4 flex flex-wrap items-baseline justify-between gap-2">
            <h2 className="section-title" id="catalog-matches">
              Other courses for “{filters.q}”
            </h2>
            <Link className="text-sm" href={`${ROUTES.COURSES_BROWSE}?q=${encodeURIComponent(filters.q)}`}>
              See all in the catalog
            </Link>
          </div>
          <div className="grid auto-rows-fr gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            {otherMatches.map((c) => (
              <CourseCard course={c} key={c.id} />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
