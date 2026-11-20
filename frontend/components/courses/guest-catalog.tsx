import { BookOpen } from "lucide-react";
import { CourseCard } from "@/components/courses/course-card";
import {
  CourseFilters,
  collectTags,
  filterAndSortCourses,
  hasActiveFilters,
  parseCourseFilters,
} from "@/components/courses/course-filters";
import { PageHeader } from "@/components/shared/page-header";
import { getPublicCourses } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";

const GUEST_CATALOG_LIMIT = 100;

interface GuestCatalogProps {
  basePath: string;
  searchParams: Promise<Record<string, string | undefined>>;
  title: string;
}

// Signed-out view of the course catalog: only the published, opted-in courses
// (`/api/public/courses`), with the same filters as the member catalog.
export async function GuestCatalog({ basePath, searchParams, title }: GuestCatalogProps) {
  const filters = parseCourseFilters(await searchParams);
  const [{ courses }, currency] = await Promise.all([getPublicCourses(GUEST_CATALOG_LIMIT), getPaymentsCurrency()]);
  const shown = filterAndSortCourses(courses, filters, new Set(), currency);

  return (
    <main className="page-container">
      <PageHeader description="Browse the catalog. Sign in to enroll and track progress." title={title} />
      <CourseFilters basePath={basePath} filters={filters} tags={collectTags(courses)} />
      {shown.length === 0 ? (
        <div className="empty-state">
          <BookOpen aria-hidden className="h-12 w-12 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">
            {hasActiveFilters(filters) ? "No courses match these filters." : "No courses are available yet."}
          </p>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {shown.map((course) => (
            <CourseCard course={course} key={course.id} />
          ))}
        </div>
      )}
    </main>
  );
}
