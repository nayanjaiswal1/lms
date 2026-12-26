import { notFound } from "next/navigation";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getRevisionContent } from "@/lib/server/revision-content";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { RevisionContent } from "@/components/revision-content/revision-content";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(() => undefined);
  return { title: course ? `Revision content · ${course.title}` : "Revision content" };
}

export default async function CourseRevisionContentPage({ params }: Props) {
  const { slug } = await params;
  const [myPerms, course] = await Promise.all([getMyPermissions(), getCourseDetailBySlug(slug).catch(() => undefined)]);
  if (!myPerms.includes(PERMISSIONS.COURSES.EDIT)) permissionDenied();
  if (!course) notFound();
  const content = await getRevisionContent(course.id);

  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Teach", href: ROUTES.TEACH }, { label: course.title, href: ROUTES.courseEdit(slug) }, { label: "Revision content" }]} />
      <PageHeader
        title="Revision content"
        description="Notes, images, tables and PDFs that enrolled learners see on the course Revision tab. Changes save automatically."
      />
      <RevisionContent courseId={course.id} editable initialContent={content} />
    </div>
  );
}
