import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { LandingPage } from "@/components/landing/landing-page";
import { getPublicCourses } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { getCurrentUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

// This page now lives under the (landing) route group, a descendant of the root layout,
// so the root layout's `%s | {name}` title template applies and the brand is not repeated here.
export const metadata: Metadata = {
  title: "Courses, labs and interview practice in one place",
  description:
    "Learn with courses, practise in real browser labs and coding problems, and revise with spaced-repetition flashcards. Free plan, no card.",
};

export default async function RootPage() {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token")?.value;

  if (accessToken) {
    const user = await getCurrentUser().catch(() => null);
    redirect(user?.default_landing_page || ROUTES.DASHBOARD);
  }

  // Degrade, don't crash: the public landing must stay up when the API is
  // down, slow, or miswired — LandingPage already handles total=0 ("New
  // courses shipping weekly") and an empty tiers array (pricing section
  // renders with no cards).
  const [{ courses, total }, tiers, currency] = await Promise.all([
    getPublicCourses(6),
    getPublicPricingTiers("individual").catch(() => []),
    getPaymentsCurrency(),
  ]);

  return <LandingPage courses={courses} currency={currency} tiers={tiers} total={total} />;
}
