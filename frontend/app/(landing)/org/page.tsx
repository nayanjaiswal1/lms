import type { Metadata } from "next";

import { OrgLandingPage } from "@/components/landing/org-landing-page";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { pageMeta } from "@/lib/seo";

export const metadata: Metadata = pageMeta("Run your training program on your own tenant", "Role-based access, a shared wiki, batch chat, and proctored assessments for colleges, bootcamps, and companies. Free up to 10 seats.");

export default async function OrgLandingRoute() {
  const tiers = await getPublicPricingTiers("org").catch(() => []);

  return <OrgLandingPage tiers={tiers} />;
}
