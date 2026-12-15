import { notFound, redirect } from "next/navigation";
import { getCourseGeoRules, getCourseTree, getFinalTestForEdit, getCertificateRule, getInstructorCourseBySlug } from "@/lib/server/courses";
import { CourseGeoRulesForm } from "@/components/courses/course-geo-rules-form";
import { CourseWizard } from "@/components/courses/course-wizard";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const course = await getInstructorCourseBySlug(slug).catch(() => undefined);
  return { title: course ? `Edit "${course.title}"` : "Edit Course" };
}

export default async function CourseSettingsPage({ params }: Props) {
  const { slug } = await params;
  const [myPerms, course] = await Promise.all([
    getMyPermissions(),
    getInstructorCourseBySlug(slug).catch(() => undefined),
  ]);
  if (!myPerms.includes(PERMISSIONS.COURSES.EDIT) || !course) {
    notFound();
  }

  const [tree, finalTest, certificateRule, geoRules] = await Promise.all([
    getCourseTree(course.id).catch(() => null),
    getFinalTestForEdit(course.id),
    getCertificateRule(course.id),
    getCourseGeoRules(course.id),
  ]);
  if (!tree) {
    notFound();
  }

  if (tree.status === "archived") {
    redirect(ROUTES.courseEdit(slug));
  }

  return (
    <div className="page-container">
      <Breadcrumb
        items={[
          { label: "Teach", href: ROUTES.TEACH },
          { label: tree.title, href: ROUTES.courseEdit(slug) },
          { label: "Settings" },
        ]}
      />

      <PageHeader title="Course settings" description={<p className="page-description">{tree.title}</p>} />
      <CourseWizard certificateRule={certificateRule} course={tree} finalTest={finalTest} />
      <CourseGeoRulesForm courseId={course.id} initial={geoRules} />
    </div>
  );
}
