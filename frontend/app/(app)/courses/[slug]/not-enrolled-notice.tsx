import Link from "next/link";
import { Lock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";
import { EnrollButton } from "./enroll-button";
import { PurchaseCourseButton } from "./purchase-course-button";

interface NotEnrolledNoticeProps {
  course: CourseDetailForViewer;
  feature: string;
}

export function NotEnrolledNotice({ course, feature }: NotEnrolledNoticeProps) {
  return (
    <div className="card-base flex flex-col items-start gap-3 p-6">
      <Lock aria-hidden className="h-5 w-5 text-muted-foreground" />
      <h2 className="section-title">Enroll to open {feature}</h2>
      <p className="text-sm text-muted-foreground">
        {feature.charAt(0).toUpperCase() + feature.slice(1)} is part of {course.title} and opens once you are enrolled.
      </p>
      <div className="w-full max-w-xs">
        {course.is_free ? (
          <EnrollButton courseId={course.id} title={course.title} />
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
        <Link href={ROUTES.course(course.slug)}>See the course overview</Link>
      </Button>
    </div>
  );
}
