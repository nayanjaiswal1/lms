import type { ReactNode } from "react";
import { CourseHeader } from "@/components/courses/course-header";
import { CourseTabs, type CourseTab } from "@/components/courses/course-tabs";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

interface CourseTabPageProps {
  course: CourseDetailForViewer;
  currency: string;
  active: CourseTab;
  batchId?: string;
  children: ReactNode;
}

/** An enrolled course's Revision or FAQ tab: breadcrumb, the course's title block, the tabs, then the tab's content. */
export function CourseTabPage({ course, currency, active, batchId, children }: CourseTabPageProps) {
  return (
    <main className="page-container">
      <Breadcrumb items={[{ label: "Courses", href: ROUTES.COURSES }, { label: course.title, href: ROUTES.course(course.slug) }, { label: active === "faq" ? "FAQ" : "Revision" }]} />
      <div className="flex max-w-3xl flex-col gap-2">
        <CourseHeader course={course} currency={currency} />
      </div>
      <CourseTabs active={active} batchId={batchId} className="my-6" slug={course.slug} />
      <div className="max-w-3xl">{children}</div>
    </main>
  );
}
