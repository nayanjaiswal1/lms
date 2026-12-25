import type { ReactNode } from "react";
import { CourseHeader } from "@/components/courses/course-header";
import { CourseTabs, type CourseTab } from "@/components/courses/course-tabs";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

const TAB_LABEL: Record<CourseTab, string> = { content: "Content", revision: "Revision", faq: "FAQ", discussions: "Discussions", reviews: "Reviews" };

interface CourseTabPageProps {
  course: CourseDetailForViewer;
  currency: string;
  active: CourseTab;
  groupId?: string;
  children: ReactNode;
}

export function CourseTabPage({ course, currency, active, groupId, children }: CourseTabPageProps) {
  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Courses", href: ROUTES.COURSES }, { label: course.title, href: ROUTES.course(course.slug) }, { label: TAB_LABEL[active] }]} />
      <div className="flex max-w-3xl flex-col gap-2">
        <CourseHeader course={course} currency={currency} />
      </div>
      <CourseTabs active={active} className="my-6" courseId={course.id} groupId={groupId} slug={course.slug} />
      <div className="max-w-3xl">{children}</div>
    </div>
  );
}
