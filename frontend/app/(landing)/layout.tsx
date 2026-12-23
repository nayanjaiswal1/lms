import type { ReactNode } from "react";
import { redirect } from "next/navigation";

import { LandingFooter } from "@/components/landing/landing-footer";
import { LandingHeaderAuto } from "@/components/landing/landing-header-auto";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/layout/skip-to-content";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";

export default async function LandingLayout({ children }: { children: ReactNode }) {
  const user = await getCurrentUser();
  if (user) redirect(user.default_landing_page || ROUTES.DASHBOARD);

  return (
    <div className="theme-landing flex min-h-dvh flex-col bg-background text-foreground">
      <SkipToContent />
      <LandingHeaderAuto />
      <div className="flex-1 focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>{children}</div>
      <LandingFooter />
    </div>
  );
}
