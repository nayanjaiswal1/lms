import type { ReactNode } from "react";

import { LandingFooter } from "@/components/landing/landing-footer";
import { LandingHeaderAuto } from "@/components/landing/landing-header-auto";
import { overusedGrotesk } from "@/components/landing/landing-fonts";

// Shared by "/" and "/org". Next keeps a layout mounted while you navigate between its pages,
// so the header, logo and audience switch stay put and only the page content changes.
export default function LandingLayout({ children }: { children: ReactNode }) {
  return (
    <div className={`theme-fanout ${overusedGrotesk.variable} min-h-dvh bg-background text-foreground`}>
      <LandingHeaderAuto />
      {children}
      <LandingFooter />
    </div>
  );
}
