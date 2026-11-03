import type { ReactNode } from "react";

import { LandingFooter } from "@/components/landing/landing-footer";
import { LandingHeaderAuto } from "@/components/landing/landing-header-auto";

// Shared by "/" and "/org". Next keeps a layout mounted while you navigate between its pages,
// so the header, logo and audience switch stay put and only the page content changes.
export default function LandingLayout({ children }: { children: ReactNode }) {
  return (
    <div className="theme-landing flex min-h-dvh flex-col bg-background text-foreground">
      <LandingHeaderAuto />
      <div className="flex-1">{children}</div>
      <LandingFooter />
    </div>
  );
}
