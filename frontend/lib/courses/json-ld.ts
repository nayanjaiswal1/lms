import type { Course } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";
import { plainSummary } from "@/lib/seo";
import { absoluteUrl, SITE_NAME, SITE_URL } from "@/lib/site";

export function courseJsonLd(course: Course, currency: string): Record<string, unknown> {
  const url = absoluteUrl(ROUTES.course(course.slug));
  return {
    "@context": "https://schema.org",
    "@type": "Course",
    name: course.title,
    description: plainSummary(course.description) || course.title,
    url,
    ...(course.cover_url && { image: course.cover_url }),
    provider: { "@type": "Organization", name: SITE_NAME, url: SITE_URL },
    ...(course.avg_rating !== null && course.review_count > 0 && {
      aggregateRating: { "@type": "AggregateRating", ratingValue: course.avg_rating, reviewCount: course.review_count },
    }),
    offers: {
      "@type": "Offer",
      category: course.is_free ? "Free" : "Paid",
      price: course.is_free ? 0 : course.price_cents / 100,
      priceCurrency: currency,
      url,
    },
    ...(course.estimated_hours && {
      hasCourseInstance: { "@type": "CourseInstance", courseMode: "Online", courseWorkload: `PT${Math.max(1, Math.round(course.estimated_hours))}H` },
    }),
  };
}
