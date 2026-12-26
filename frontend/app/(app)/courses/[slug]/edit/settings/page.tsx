import { notFound, redirect } from "next/navigation";
import { getCourseAccessRules, getCourseGeoRules, getCourses, getCourseSEO, getCourseTree, getFinalTestForEdit, getCertificateRule, getCourseDetailBySlug } from "@/lib/server/courses";
import { CourseGeoRulesForm } from "@/components/courses/course-geo-rules-form";
import { CourseAccessRulesForm } from "@/components/courses/course-access-rules-form";
import { CourseSEOForm } from "@/components/courses/course-seo-form";
import { LessonImportForm } from "@/components/courses/lesson-import-form";
import { CourseWizard } from "@/components/courses/course-wizard";
import { CourseRevenueSharesForm } from "@/components/courses/course-revenue-shares-form";
import { getRevenueShares } from "@/lib/billing/server";
import { getOrgMembersAll } from "@/lib/server/groups";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(() => undefined);
  return { title: course ? `Edit "${course.title}"` : "Edit Course" };
}

export default async function CourseSettingsPage({ params }: Props) {
  const { slug } = await params;
  const [myPerms, course] = await Promise.all([
    getMyPermissions(),
    getCourseDetailBySlug(slug).catch(() => undefined),
  ]);
  if (!myPerms.includes(PERMISSIONS.COURSES.EDIT)) permissionDenied();
  if (!course) notFound();

  const [tree, finalTest, certificateRule, geoRules, accessRules, seo, courses] = await Promise.all([
    getCourseTree(course.id).catch(() => null),
    getFinalTestForEdit(course.id),
    getCertificateRule(course.id),
    getCourseGeoRules(course.id),
    getCourseAccessRules(course.id),
    getCourseSEO(course.id),
    getCourses(),
  ]);
  const managesOrg = myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG);
  const [shares, people] = managesOrg ? await Promise.all([getRevenueShares(course.id), getOrgMembersAll(course.org_id)]) : [[], []];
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
      <LessonImportForm courseId={course.id} />
      <CourseAccessRulesForm
        key={tree.sections.map((s) => s.modules.length).join()}
        courseId={course.id}
        courses={courses.filter((c) => c.id !== course.id).map((c) => ({ id: c.id, title: c.title }))}
        initial={accessRules}
        sections={tree.sections}
      />
      {managesOrg && <CourseRevenueSharesForm courseId={course.id} initial={shares} people={people.map((p) => ({ id: p.user_id, name: p.name }))} />}
      <CourseSEOForm courseId={course.id} initial={seo} />
      <CourseGeoRulesForm courseId={course.id} initial={geoRules} />
    </div>
  );
}
