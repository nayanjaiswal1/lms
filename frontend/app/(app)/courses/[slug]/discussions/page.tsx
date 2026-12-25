import { notFound } from "next/navigation";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { nullIfMissing } from "@/lib/server/api";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getDiscussions, getPinnedDiscussions } from "@/lib/discussions/server";
import type { DiscussionFilter } from "@/lib/discussions/types";
import { NotEnrolledNotice } from "../not-enrolled-notice";
import { NewDiscussionForm } from "./new-discussion-form";
import { DiscussionList } from "./discussion-list";
import { DiscussionSearch } from "./discussion-search";

interface Props {
  params: Promise<{ slug: string }>;
  searchParams: Promise<DiscussionFilter>;
}

export const metadata = { title: "Discussions" };

export default async function CourseDiscussionsPage({ params, searchParams }: Props) {
  const [{ slug }, { module_id, tag, q }] = await Promise.all([params, searchParams]);
  const filter: DiscussionFilter = { module_id, tag, q };
  const [course, currency] = await Promise.all([getCourseDetailBySlug(slug).catch(nullIfMissing), getPaymentsCurrency()]);
  if (!course) notFound();
  const lists = await Promise.all([getPinnedDiscussions(course.id, filter), getDiscussions(course.id, filter)]).catch(() => null);
  if (!lists) {
    return (
      <CourseTabPage active="discussions" course={course} currency={currency}>
        <NotEnrolledNotice course={course} feature="the discussions" />
      </CourseTabPage>
    );
  }
  const [pinned, page] = lists;
  const lessons = course.sections.flatMap((s) => s.modules).map((m) => ({ value: m.id, label: m.title }));

  return (
    <CourseTabPage active="discussions" course={course} currency={currency}>
      <div className="flex flex-col gap-6">
        <NewDiscussionForm courseId={course.id} lessonId={module_id} lessons={lessons} slug={slug} />
        <DiscussionSearch filter={filter} lessonTitle={lessons.find((l) => l.value === module_id)?.label} slug={slug} />
        <DiscussionList courseId={course.id} filter={filter} page={page} pinned={pinned.items} slug={slug} />
      </div>
    </CourseTabPage>
  );
}
