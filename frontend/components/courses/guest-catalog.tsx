import { BookOpen } from "lucide-react";
import { CourseCard } from "@/components/courses/course-card";
import {
  CourseFilters,
  filterAndSortCourses,
  hasActiveFilters,
  parseCourseFilters,
} from "@/components/courses/course-filters";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import type { MessageKey } from "@/lib/i18n/messages/en";
import { getPublicCourses } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getI18n } from "@/lib/server/i18n";

const GUEST_CATALOG_LIMIT = 100;

interface GuestCatalogProps {
  basePath: string;
  searchParams: Promise<Record<string, string | undefined>>;
  title: MessageKey;
}

export async function GuestCatalog({ basePath, searchParams, title }: GuestCatalogProps) {
  const { t } = await getI18n();
  const filters = parseCourseFilters(await searchParams);
  const [{ courses }, currency] = await Promise.all([getPublicCourses(GUEST_CATALOG_LIMIT), getPaymentsCurrency()]);
  const shown = filterAndSortCourses(courses, filters, new Set(), currency);

  return (
    <div className="page-container">
      <PageHeader description={t("Browse the catalog. Sign in to enroll and track progress.")} title={t(title)} />
      <CourseFilters basePath={basePath} currency={currency} filters={filters} courses={courses} />
      {shown.length === 0 ? (
        <div className="empty-state">
          <BookOpen aria-hidden className="h-12 w-12 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">
            {hasActiveFilters(filters) ? t("No courses match these filters.") : t("No courses are available yet.")}
          </p>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {shown.map((course) => (
            <CourseCard course={course} key={course.id} />
          ))}
        </div>
      )}
    </div>
  );
}
