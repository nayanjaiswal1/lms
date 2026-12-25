import { Fragment } from "react";
import Link from "next/link";
import { ChevronDown, Layers, Lock } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ModuleTypeIcon } from "@/components/courses/module-type-icon";
import { CourseCover } from "@/components/courses/course-cover";
import { CourseIncludes } from "@/components/courses/course-details";
import { WishlistButton } from "@/components/courses/wishlist-button";
import { CourseHeader } from "@/components/courses/course-header";
import { FAQPanel } from "@/components/shared/faq-panel";
import { ANON_READABLE_TYPES, moduleKindLabel } from "@/lib/courses/module-types";
import { groupSections } from "@/lib/courses/section-groups";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import type { CourseFAQ } from "@/lib/server/messaging";
import ROUTES from "@/lib/routes";
import { EnrollCta } from "./enroll-cta";
import { PurchaseCourseButton } from "./purchase-course-button";
import { formatMinutes } from "@/lib/courses/tracker";
import { getI18n } from "@/lib/server/i18n";

interface PublicOverviewProps {
  course: CourseDetailForViewer;
  currency: string;
  faqs: CourseFAQ[];
  guest?: boolean;
  wishlisted?: boolean;
}

export async function PublicOverview({ course, currency, faqs, guest = false, wishlisted = false }: PublicOverviewProps) {
  const { t, text, plural, intlLocale } = await getI18n();
  const courseId = course.id;
  const sections = course.sections ?? [];

  return (
    <>
      <div className="mb-8 flex flex-col gap-6 lg:flex-row lg:items-start lg:gap-8">
        <div className="flex min-w-0 flex-1 flex-col gap-2">
          <CourseHeader
            actions={guest ? undefined : <WishlistButton courseId={courseId} initial={wishlisted} />}
            course={course}
            currency={currency}
          />
        </div>
        <CourseCover className="lg:w-96" title={course.title} url={course.cover_url} />
      </div>

      <div className="flex flex-col gap-8 lg:flex-row lg:items-start lg:gap-12">
        <section className="flex min-w-0 flex-1 flex-col gap-4">
          <h2 className="section-title">{t("Curriculum")}</h2>

          {sections.length === 0 ? (
            <div className="card-base empty-state">
              <Layers aria-hidden className="empty-state-icon" />
              <p>{t("Curriculum coming soon.")}</p>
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
                        {plural({ one: "{count} lesson", other: "{count} lessons" }, section.modules.length)}
                      </span>
                    </summary>

                    {section.modules.length === 0 ? (
                      <p className="border-t border-border px-6 py-3 ps-10 text-sm text-muted-foreground">{t("No lessons yet.")}</p>
                    ) : (
                      <ul className="flex list-none flex-col">
                        {section.modules.map((mod) => {
                          const isLocked = !mod.is_free_preview && !(guest && ANON_READABLE_TYPES.has(mod.type));
                          const row = (
                            <>
                              <ModuleTypeIcon className="h-4 w-4 shrink-0 text-muted-foreground" hasLab={Boolean(mod.lab_id)} type={mod.type} />
                              <span className="min-w-0 flex-1 truncate">{mod.title}</span>
                              <span className="hidden shrink-0 text-xs text-muted-foreground sm:inline">{text(moduleKindLabel(mod.type, Boolean(mod.lab_id)))}</span>
                              {mod.is_free_preview && (
                                <Badge className="shrink-0 text-xs" variant="secondary">
                                  {t("Preview")}
                                </Badge>
                              )}
                              {isLocked ? (
                                <Lock aria-label={t("Requires enrollment")} className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                              ) : (
                                mod.estimated_minutes && <span className="shrink-0 text-xs text-muted-foreground">{formatMinutes(mod.estimated_minutes, t)}</span>
                              )}
                            </>
                          );
                          return (
                            <li className="border-t border-border first:border-t-0" key={mod.id}>
                              {isLocked ? (
                                <div className="flex items-center gap-3 px-6 py-3 ps-10 text-sm text-muted-foreground">{row}</div>
                              ) : (
                                <Link
                                  className="flex items-center gap-3 px-6 py-3 ps-10 text-sm text-foreground transition-colors duration-fast hover:bg-muted"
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

          {faqs.length > 0 && <FAQPanel faqs={faqs} />}
        </section>

        <aside className="w-full lg:w-80 lg:shrink-0">
          <div className="card-raised flex flex-col gap-8 p-8 lg:sticky lg:top-20">
            {course.regional_price && !course.is_free ? (
              <div className="stack-sm">
                <p className="text-2xl font-bold">
                  {formatMoney(course.regional_price.amount_cents, currency, intlLocale)}{" "}
                  <s className="text-base font-normal text-muted-foreground">{formatMoney(course.price_cents, currency, intlLocale)}</s>
                </p>
                <p className="text-sm text-muted-foreground">
                  {t("Regional price for {country}: {percent}% off. Your billing address must be in {country}.", { country: course.regional_price.country, percent: course.regional_price.percent })}
                </p>
              </div>
            ) : (
              <p className="text-2xl font-bold">{course.is_free ? t("Free") : formatMoney(course.price_cents, currency, intlLocale)}</p>
            )}
            {guest ? (
              <Button asChild className="w-full" size="lg">
                <Link href={`${ROUTES.LOGIN}?next=${encodeURIComponent(ROUTES.course(course.slug))}`}>{t("Sign in to enroll")}</Link>
              </Button>
            ) : course.is_free ? (
              <EnrollCta courseId={courseId} title={course.title} />
            ) : (
              <PurchaseCourseButton fullPriceCents={course.price_cents} courseId={courseId} courseSlug={course.slug} priceCents={course.regional_price?.amount_cents ?? course.price_cents} title={course.title} />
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
