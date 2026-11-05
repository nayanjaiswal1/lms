import type { Metadata } from "next";

import { LandingPage } from "@/components/landing/landing-page";
import { getPublicCourses } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { JsonLd } from "@/components/seo/json-ld";
import { pageMeta } from "@/lib/seo";
import { absoluteUrl, SITE_DESCRIPTION, SITE_NAME, SITE_URL } from "@/lib/site";

// This page now lives under the (landing) route group, a descendant of the root layout,
// so the root layout's `%s | {name}` title template applies and the brand is not repeated here.
export const metadata: Metadata = pageMeta("Courses, labs and interview practice in one place", "Learn with courses, practise in real browser labs and coding problems, and revise with spaced-repetition flashcards. Free plan, no card.");

// Google reads these for the site name and logo in results; no SearchAction (the sitelinks search box is gone).
const ORGANIZATION_LD = { "@context": "https://schema.org", "@type": "Organization", name: SITE_NAME, url: SITE_URL, logo: absoluteUrl("/icons/icon-512.png"), description: SITE_DESCRIPTION };
const WEBSITE_LD = { "@context": "https://schema.org", "@type": "WebSite", name: SITE_NAME, url: SITE_URL };

export default async function RootPage() {
  // Degrade, don't crash: the public landing must stay up when the API is
  // down, slow, or miswired — LandingPage already handles total=0 ("New
  // courses shipping weekly") and an empty tiers array (pricing section
  // renders with no cards).
  const [{ courses, total }, tiers, currency] = await Promise.all([
    getPublicCourses(6),
    getPublicPricingTiers("individual").catch(() => []),
    getPaymentsCurrency(),
  ]);

  return (
    <>
      <JsonLd data={ORGANIZATION_LD} />
      <JsonLd data={WEBSITE_LD} />
      <LandingPage courses={courses} currency={currency} tiers={tiers} total={total} />
    </>
  );
}
