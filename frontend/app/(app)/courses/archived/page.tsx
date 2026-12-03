import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseCard } from "@/components/courses/course-card";
import { UnarchiveButton } from "@/components/courses/unarchive-button";
import { PageHeader } from "@/components/shared/page-header";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";
import { getEnrollments } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

export const metadata = { title: COPY.ARCHIVED_TITLE };

// Learner's archived enrollments: hidden from My Courses, still openable, each restorable.
export default async function ArchivedCoursesPage() {
  const enrollments = await getEnrollments({ archived: true });

  return (
    <main className="page-container">
      <PageHeader description={COPY.ARCHIVED_SUBTITLE} title={COPY.ARCHIVED_TITLE}>
        <Button asChild variant="outline">
          <Link href={ROUTES.COURSES}>
            <ArrowLeft aria-hidden className="mr-2 h-4 w-4" />
            My Courses
          </Link>
        </Button>
      </PageHeader>
      {enrollments.length === 0 ? (
        <p className="py-16 text-center text-sm text-muted-foreground">{COPY.ARCHIVED_EMPTY}</p>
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
    </main>
  );
}
