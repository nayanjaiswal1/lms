import type { ReactNode } from "react";
import { redirect } from "next/navigation";

import { LandingFooter } from "@/components/landing/landing-footer";
import { LandingHeaderAuto } from "@/components/landing/landing-header-auto";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";

// Shared by "/" and "/org". Next keeps a layout mounted while you navigate between its pages,
// so the header, logo and audience switch stay put and only the page content changes.
// The signed-in redirect lives here, not in the pages: a layout is not behind loading.tsx, so the redirect lands
// before any landing chrome streams. In a page it flashed the header, skeleton and footer first (worst on the first
// visit after a long gap, when the proxy also refreshes the token). Resolve the user, not the cookie: a stale token
// must fall through to the landing page instead of looping through /dashboard -> /login.
export default async function LandingLayout({ children }: { children: ReactNode }) {
  const user = await getCurrentUser();
  if (user) redirect(user.default_landing_page || ROUTES.DASHBOARD);

  return (
    <div className="theme-landing flex min-h-dvh flex-col bg-background text-foreground">
      <LandingHeaderAuto />
      <div className="flex-1">{children}</div>
      <LandingFooter />
    </div>
  );
}
