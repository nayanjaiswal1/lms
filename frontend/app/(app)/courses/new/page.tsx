import { CourseWizard } from "@/components/courses/course-wizard";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import ROUTES from "@/lib/routes";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata = { title: "New course" };

export default async function NewCoursePage() {
  await requireAnyPermission([PERMISSIONS.COURSES.CREATE]);
  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Teach", href: ROUTES.TEACH }, { label: "New" }]} />

      <PageHeader title="Create a New Course">
        <p className="text-muted-foreground text-sm">
          Build your course structure, add content blocks, then publish when ready.
        </p>
      </PageHeader>
      <CourseWizard />
    </div>
  );
}
