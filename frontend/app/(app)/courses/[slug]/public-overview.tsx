import { Fragment } from "react";
import Link from "next/link";
import { ChevronDown, FileText, Layers, Lock } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { CourseCover } from "@/components/courses/course-cover";
import { CourseIncludes } from "@/components/courses/course-details";
import { CourseHeader } from "@/components/courses/course-header";
import { FAQPanel } from "@/components/shared/faq-panel";
import { enrollAction } from "@/lib/courses/actions";
import { MODULE_TYPE_ICON, MODULE_TYPE_LABEL } from "@/lib/courses/module-types";
import { groupSections } from "@/lib/courses/section-groups";
import { formatMoney } from "@/lib/money";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import type { CourseFAQ } from "@/lib/server/messaging";
import ROUTES from "@/lib/routes";
import { PurchaseCourseButton } from "./purchase-course-button";

interface PublicOverviewProps {
  course: CourseDetailForViewer;
  currency: string;
  faqs: CourseFAQ[];
}

/** What a visitor who has not enrolled sees: the curriculum with its free previews, and how to enroll or buy. */
export function PublicOverview({ course, currency, faqs }: PublicOverviewProps) {
  const courseId = course.id;
  const sections = course.sections ?? [];

  async function handleEnroll() {
    "use server";
    await enrollAction(courseId);
  }

  return (
    <>
      <div className="mb-8 flex flex-col gap-6 lg:flex-row lg:items-start lg:gap-8">
        <div className="flex min-w-0 flex-1 flex-col gap-2">
          <CourseHeader course={course} currency={currency} />
        </div>
        <CourseCover className="lg:w-96" title={course.title} url={course.cover_url} />
      </div>

      <div className="flex flex-col gap-8 lg:flex-row lg:items-start lg:gap-12">
        <section className="flex min-w-0 flex-1 flex-col gap-4">
          <h2 className="section-title">Curriculum</h2>

          {sections.length === 0 ? (
            <div className="card-base empty-state">
              <Layers aria-hidden className="empty-state-icon" />
              <p>Curriculum coming soon.</p>
            </div>
          ) : (
            <div className="card-base flex flex-col divide-y divide-border p-0">
              {groupSections(sections).map(({ section, isGroupStart }) => (
                <Fragment key={section.id}>
                  {isGroupStart && (
                    <p className="px-6 py-3 text-xs font-semibold uppercase tracking-widest text-muted-foreground">{section.group_title}</p>
                  )}
                  <details className="group">
                    <summary className="flex cursor-pointer list-none items-center gap-3 px-6 py-4 transition-colors duration-fast hover:bg-muted">
                      <ChevronDown aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-180" />
                      <span className="min-w-0 flex-1 truncate font-semibold">{section.title}</span>
                      <span className="shrink-0 text-xs text-muted-foreground">
                        {section.modules.length} module{section.modules.length === 1 ? "" : "s"}
                      </span>
                    </summary>

                    {section.modules.length === 0 ? (
                      <p className="border-t border-border px-6 py-3 pl-10 text-sm text-muted-foreground">No modules yet.</p>
                    ) : (
                      <ul className="flex list-none flex-col">
                        {section.modules.map((mod) => {
                          const Icon = MODULE_TYPE_ICON[mod.type] ?? FileText;
                          const isLocked = !mod.is_free_preview;
                          const row = (
                            <>
                              <Icon aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
                              <span className="min-w-0 flex-1 truncate">{mod.title}</span>
                              <span className="hidden shrink-0 text-xs text-muted-foreground sm:inline">{MODULE_TYPE_LABEL[mod.type] ?? mod.type}</span>
                              {mod.is_free_preview && (
                                <Badge className="shrink-0 text-xs" variant="secondary">
                                  Preview
                                </Badge>
                              )}
                              {isLocked ? (
                                <Lock aria-label="Requires enrollment" className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                              ) : (
                                mod.estimated_minutes && <span className="shrink-0 text-xs text-muted-foreground">{mod.estimated_minutes}m</span>
                              )}
                            </>
                          );
                          return (
                            <li className="border-t border-border first:border-t-0" key={mod.id}>
                              {isLocked ? (
                                <div className="flex items-center gap-3 px-6 py-3 pl-10 text-sm text-muted-foreground">{row}</div>
                              ) : (
                                <Link
                                  className="flex items-center gap-3 px-6 py-3 pl-10 text-sm text-foreground transition-colors duration-fast hover:bg-muted"
                                  href={ROUTES.courseLearnModule(course.slug, mod.id)}
                                  prefetch={false}
                                >
                                  {row}
                                </Link>
                              )}
                            </li>
                          );
                        })}
                      </ul>
                    )}
                  </details>
                </Fragment>
              ))}
            </div>
          )}

          <FAQPanel faqs={faqs} />
        </section>

        <aside className="w-full lg:w-80 lg:shrink-0">
          <div className="card-raised flex flex-col gap-8 p-8 lg:sticky lg:top-20">
            <p className="text-2xl font-bold">{course.is_free ? "Free" : formatMoney(course.price_cents, currency)}</p>
            {course.is_free ? (
              <form action={handleEnroll}>
                <Button className="w-full" size="lg" type="submit">
                  Enroll for free
                </Button>
              </form>
            ) : (
              <PurchaseCourseButton courseId={courseId} courseSlug={course.slug} priceCents={course.price_cents} />
            )}

            <div className="border-t border-border pt-6 empty:hidden">
              <CourseIncludes course={course} showPreviews />
            </div>
          </div>
        </aside>
      </div>
    </>
  );
}
