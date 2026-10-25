import { redirect } from "next/navigation";
import { CourseRowCardV2 } from "@/components/courses/course-row-card-v2";
import { getEnrollments } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Your courses" };

export default async function CoursesV2Page() {
  const enrollments = await getEnrollments();
  if (enrollments.length === 0) redirect(ROUTES.COURSES_BROWSE);

  const mine = [...enrollments].sort((a, b) =>
    (b.progress.last_activity_at ?? b.enrolled_at).localeCompare(a.progress.last_activity_at ?? a.enrolled_at),
  );

  return (
    <main className="page-container">
      <h1 className="page-title">Your courses</h1>
      <div className="mt-6 grid gap-4 lg:grid-cols-2">
        {mine.map((e) => (
          <CourseRowCardV2 course={e.course} key={e.id} progress={e.progress} />
        ))}
      </div>
    </main>
  );
}
