import type { Metadata } from "next";

import { LandingPage } from "@/components/landing/landing-page";
import { getPublicCourses } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { getPublicPlanOffers } from "@/lib/server/subscriptions";
import { JsonLd } from "@/components/seo/json-ld";
import { pageMeta } from "@/lib/seo";
import { absoluteUrl, SITE_DESCRIPTION, SITE_NAME, SITE_URL } from "@/lib/site";

export const metadata: Metadata = pageMeta("Courses, labs and interview practice in one place", "Learn with courses, practise in real browser labs and coding problems, and revise with spaced-repetition flashcards. Free plan, no card.");

const ORGANIZATION_LD = { "@context": "https://schema.org", "@type": "Organization", name: SITE_NAME, url: SITE_URL, logo: absoluteUrl("/icons/icon-512.png"), description: SITE_DESCRIPTION };
const WEBSITE_LD = { "@context": "https://schema.org", "@type": "WebSite", name: SITE_NAME, url: SITE_URL };

export default async function RootPage() {
  const [{ courses, total }, tiers, currency, offers] = await Promise.all([
    getPublicCourses(6),
    getPublicPricingTiers("individual").catch(() => []),
    getPaymentsCurrency(),
    getPublicPlanOffers("individual").catch(() => []),
  ]);

  return (
    <>
      <JsonLd data={ORGANIZATION_LD} />
      <JsonLd data={WEBSITE_LD} />
      <LandingPage courses={courses} currency={currency} offers={offers} tiers={tiers} total={total} />
    </>
  );
}
