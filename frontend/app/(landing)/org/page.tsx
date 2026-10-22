import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { OrgLandingPage } from "@/components/landing/org-landing-page";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import ROUTES from "@/lib/routes";

// Like app/(landing)/page.tsx, this is a descendant of the root layout, so the
// root layout's `%s | {name}` title template applies normally here.
export const metadata: Metadata = {
  title: "Run your training program on your own tenant",
  description:
    "Role-based access, a shared wiki, batch chat, and proctored assessments for colleges, bootcamps, and companies. Free up to 10 seats.",
};

export default async function OrgLandingRoute() {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token")?.value;

  if (accessToken) {
    redirect(ROUTES.DASHBOARD);
  }

  // Degrade, don't crash — same as app/(landing)/page.tsx: an empty tiers array renders
  // the pricing section with no cards. Branding already swallows its own errors.
  const tiers = await getPublicPricingTiers("org").catch(() => []);

  return <OrgLandingPage tiers={tiers} />;
}
