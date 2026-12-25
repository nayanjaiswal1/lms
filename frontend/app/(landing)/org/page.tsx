import type { Metadata } from "next";

import { OrgLandingPage } from "@/components/landing/org-landing-page";
import { dpaContactEmail, supportContactEmail } from "@/lib/legal-constants";
import ROUTES from "@/lib/routes";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { getPublicPlanOffers } from "@/lib/server/subscriptions";
import { pageMeta } from "@/lib/seo";

export const metadata: Metadata = pageMeta("Run your training program on your own tenant", "Role-based access, a shared wiki, batch chat and mentor sessions for colleges, bootcamps, and companies. Free up to 10 seats.");

export default async function OrgLandingRoute() {
  const [tiers, offers] = await Promise.all([getPublicPricingTiers("org").catch(() => []), getPublicPlanOffers("org").catch(() => [])]);

  const contactEmail = dpaContactEmail() ?? supportContactEmail();
  const contactHref = contactEmail ? `mailto:${contactEmail}` : ROUTES.CONTACT;

  return <OrgLandingPage contactHref={contactHref} offers={offers} tiers={tiers} />;
}
