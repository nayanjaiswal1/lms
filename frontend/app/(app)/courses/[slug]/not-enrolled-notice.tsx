import Link from "next/link";
import { Lock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import type { MessageKey } from "@/lib/i18n/messages/en";
import ROUTES from "@/lib/routes";
import { EnrollCta } from "./enroll-cta";
import { PurchaseCourseButton } from "./purchase-course-button";
import { getI18n } from "@/lib/server/i18n";

interface NotEnrolledNoticeProps {
  course: CourseDetailForViewer;
  feature: MessageKey;
}

export async function NotEnrolledNotice({ course, feature }: NotEnrolledNoticeProps) {
  const { t } = await getI18n();
  const name = t(feature);
  return (
    <div className="card-base flex flex-col items-start gap-3 p-6">
      <Lock aria-hidden className="h-5 w-5 text-muted-foreground" />
      <h2 className="section-title">{t("Enroll to open {feature}", { feature: name })}</h2>
      <p className="text-sm text-muted-foreground">
        {t("{feature} is part of {title} and opens once you are enrolled.", { feature: name.charAt(0).toUpperCase() + name.slice(1), title: course.title })}
      </p>
      <div className="w-full max-w-xs">
        {course.is_free ? (
          <EnrollCta courseId={course.id} title={course.title} />
        ) : (
          <PurchaseCourseButton
            courseId={course.id}
            courseSlug={course.slug}
            fullPriceCents={course.price_cents}
            priceCents={course.regional_price?.amount_cents ?? course.price_cents}
            title={course.title}
          />
        )}
      </div>
      <Button asChild size="sm" variant="ghost">
        <Link href={ROUTES.course(course.slug)}>{t("See the course overview")}</Link>
      </Button>
    </div>
  );
}
