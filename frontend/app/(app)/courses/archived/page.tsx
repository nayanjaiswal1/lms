import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseCard } from "@/components/courses/course-card";
import { UnarchiveButton } from "@/components/courses/unarchive-button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";
import { getEnrollments } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata() {
  const { t } = await getI18n();
  return { title: t(COPY.ARCHIVED_TITLE) };
}

export default async function ArchivedCoursesPage() {
  const { t } = await getI18n();
  const enrollments = await getEnrollments({ archived: true });

  return (
    <div className="page-container">
      <PageHeader description={t(COPY.ARCHIVED_SUBTITLE)} title={t(COPY.ARCHIVED_TITLE)}>
        <Button asChild variant="outline">
          <Link href={ROUTES.COURSES}>
            <ArrowLeft aria-hidden className="me-2 h-4 w-4" />
            {t("My Courses")}
          </Link>
        </Button>
      </PageHeader>
      {enrollments.length === 0 ? (
        <p className="py-16 text-center text-sm text-muted-foreground">{t(COPY.ARCHIVED_EMPTY)}</p>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {enrollments.map((e) => (
            <div className="flex flex-col gap-2" key={e.id}>
              <CourseCard course={e.course} enrolled progress={e.progress} progressPct={e.progress.pct} />
              <UnarchiveButton courseId={e.course_id} courseTitle={e.course.title} />
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
