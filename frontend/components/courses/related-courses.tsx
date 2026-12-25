import Link from "next/link";
import { CourseCardCover } from "@/components/courses/course-card-cover";
import { DifficultyPill } from "@/components/courses/difficulty-pill";
import type { MessageKey } from "@/lib/i18n/messages/en";
import { getRelatedCourses, type RelatedReason } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

const REASON_LABEL: Record<RelatedReason, MessageKey> = {
  similar: "Similar content",
  taken_together: "Often taken together",
  same_topics: "Same topics",
  popular: "Popular here",
};

interface RelatedCoursesProps {
  courseId: string;
}

export async function RelatedCourses({ courseId }: RelatedCoursesProps) {
  const { t } = await getI18n();
  const courses = await getRelatedCourses(courseId).catch(() => []);
  if (courses.length === 0) return null;

  return (
    <section aria-labelledby="related-courses" className="mt-10">
      <h2 className="section-title" id="related-courses">{t("Related courses")}</h2>
      <ul className="card-grid mt-4">
        {courses.map((c) => (
          <li key={c.id}>
            <Link className="card-interactive flex h-full flex-col overflow-hidden" href={ROUTES.course(c.slug)}>
              <CourseCardCover course={c} />
              <div className="flex flex-1 flex-col gap-2 p-4">
                <div className="flex items-start justify-between gap-2">
                  <h3 className="min-w-0 truncate text-base font-semibold">{c.title}</h3>
                  <DifficultyPill difficulty={c.difficulty} />
                </div>
                {c.description && <p className="line-clamp-2 text-sm text-muted-foreground">{c.description}</p>}
                <p className="mt-auto text-xs text-muted-foreground">{t(REASON_LABEL[c.reason])}</p>
              </div>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
