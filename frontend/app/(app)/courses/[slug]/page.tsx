import { nullIfMissing } from "@/lib/server/api";
import { cookies } from "next/headers";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { CourseActionsMenu } from "@/components/courses/course-actions-menu";
import { CourseCover } from "@/components/courses/course-cover";
import { CourseDetails } from "@/components/courses/course-details";
import { CourseExtras } from "@/components/courses/course-extras";
import { CourseHeader } from "@/components/courses/course-header";
import { CourseTabs } from "@/components/courses/course-tabs";
import { CourseTracker } from "@/components/courses/course-tracker";
import { RelatedCourses } from "@/components/courses/related-courses";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getCourseDetailBySlug, getPublicCourseSEO, getPublicCourseTree, getEnrollments, getWishlistIds, getFinalTest, getMyCertificateForCourse, checkThresholdCertificate } from "@/lib/server/courses";
import { JsonLd } from "@/components/seo/json-ld";
import { plainSummary } from "@/lib/seo";
import { courseJsonLd } from "@/lib/courses/json-ld";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getWikiSpaces } from "@/lib/server/wiki";
import { getCourseFAQs } from "@/lib/server/messaging";
import ROUTES from "@/lib/routes";
import { PublicOverview } from "./public-overview";
import { getI18n } from "@/lib/server/i18n";

interface Props {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ groupId?: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const signedIn = Boolean((await cookies()).get("access_token")?.value);
  const course = signedIn ? await getCourseDetailBySlug(slug).catch(() => null) : await getPublicCourseTree(slug).catch(() => null);
  if (!course) return { title: (await getI18n()).t("Page not found") };
  const seo = await getPublicCourseSEO(slug);
  const title = seo?.meta_title || course.title;
  const description = seo?.meta_description || plainSummary(course.description) || undefined;
  return {
    title,
    description,
    keywords: seo?.meta_keywords,
    alternates: { canonical: ROUTES.course(slug) },
    openGraph: { type: "website", title, description, images: course.cover_url ? [course.cover_url] : undefined },
  };
}

export default async function CourseDetailPage({ params, searchParams }: Props) {
  const { t } = await getI18n();
  const { slug } = await params;
  const { groupId } = await searchParams;

  if (!(await cookies()).get("access_token")?.value) {
    const tree = await getPublicCourseTree(slug);
    if (!tree) notFound();
    const guestCourse = { ...tree, is_enrolled: false, progress: null, my_rating: null, my_comment: "", bundles: [] };
    const currency = await getPaymentsCurrency();
    return (
      <div className="page-container">
        <JsonLd data={courseJsonLd(tree, currency)} />
        <Breadcrumb items={[{ label: t("Courses"), href: ROUTES.COURSES }, { label: tree.title }]} />
        <PublicOverview guest course={guestCourse} currency={currency} faqs={[]} />
      </div>
    );
  }

  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();

  const courseId = course.id;
  const isEnrolled = course.is_enrolled;

  const [faqs, wikiSpaces, finalTest, myCertificate, currency, archivedEnrollments, wishlistIds] = await Promise.all([
    isEnrolled ? Promise.resolve([]) : getCourseFAQs(courseId).catch(() => []),
    isEnrolled ? getWikiSpaces().catch(() => []) : Promise.resolve([]),
    isEnrolled ? getFinalTest(courseId) : Promise.resolve(null),
    isEnrolled ? getMyCertificateForCourse(courseId).then((cert) => cert ?? checkThresholdCertificate(courseId)) : Promise.resolve(null),
    getPaymentsCurrency(),
    isEnrolled ? getEnrollments({ archived: true }).catch(() => []) : Promise.resolve([]),
    isEnrolled ? Promise.resolve([]) : getWishlistIds(),
  ]);

  const breadcrumb = <Breadcrumb items={[{ label: t("Courses"), href: ROUTES.COURSES }, { label: course.title }]} />;

  if (!isEnrolled) {
    return (
      <div className="page-container">
        {breadcrumb}
        <PublicOverview course={course} currency={currency} faqs={faqs} wishlisted={wishlistIds.includes(courseId)} />
        <Suspense fallback={null}>
          <RelatedCourses courseId={courseId} />
        </Suspense>
      </div>
    );
  }

  const sections = course.sections ?? [];
  const progress = course.progress?.modules ?? [];
  const archived = archivedEnrollments.some((e) => e.course_id === courseId);
  const docsSpace = wikiSpaces.find((s) => s.course_id === courseId) ?? null;

  return (
    <div className="page-container">
      {breadcrumb}
      <CourseTracker
        courseId={courseId}
        enforceSequential={course.enforce_sequential ?? false}
        checksOn={!course.disable_knowledge_check}
        cover={<CourseCover className="rounded-none border-0" title={course.title} url={course.cover_url} />}
        details={<CourseDetails course={course} />}
        header={
          <CourseHeader
            actions={<CourseActionsMenu archived={archived} courseId={courseId} isFree={course.is_free} />}
            course={course}
            currency={currency}
          />
        }
        progress={progress}
        sections={sections}
        slug={course.slug}
        tabs={<CourseTabs active="content" courseId={course.id} groupId={groupId} slug={course.slug} />}
      />
      <CourseExtras
        certificateUuid={myCertificate?.cert_uuid ?? null}
        docsSlug={docsSpace?.slug ?? null}
        hasFinalTest={Boolean(finalTest)}
        slug={course.slug}
      />
      <Suspense fallback={null}>
        <RelatedCourses courseId={courseId} />
      </Suspense>
    </div>
  );
}
