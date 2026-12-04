import Link from "next/link";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { BrandMark } from "@/components/shared/brand-mark";
import { LandingAudienceTabs } from "@/components/landing/landing-audience-tabs";
import ROUTES from "@/lib/routes";

interface NavLink {
  label: string;
  href: string;
}

interface LandingHeaderProps {
  audience: "individual" | "org";
  navLinks: readonly NavLink[];
}

// Frosted bar in the Apple style: slim, translucent, anchor links centred, one primary action.
// Phones: brand + actions on the first row, audience switch and anchor links on a scrollable second row.
export function LandingHeader({ audience, navLinks }: LandingHeaderProps) {
  return (
    <header className="sticky top-0 z-raised border-b border-border/60 bg-background/70 backdrop-blur-xl">
      <div className="page-container grid h-14 grid-cols-[auto_1fr_auto] items-center gap-4">
        <Link aria-label="MindForge home" href={ROUTES.HOME}>
          {/* Glyph-only below sm so the row never scrolls sideways at 360px. */}
          <BrandMark nameClassName="sr-only sm:not-sr-only" />
        </Link>

        <nav aria-label="Main" className="hidden items-center justify-center gap-1 lg:flex">
          {navLinks.map(({ label, href }) => (
            <a
              className="rounded-full px-3.5 py-1.5 text-sm font-medium text-muted-foreground transition-colors duration-fast hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              href={href}
              key={href}
            >
              {label}
            </a>
          ))}
        </nav>

        <div className="col-start-3 flex items-center justify-end gap-1 sm:gap-2 lg:col-start-auto">
          <LandingAudienceTabs audience={audience} className="hidden md:grid" />
          <Button asChild variant="ghost">
            <Link href={ROUTES.LOGIN}>Log in</Link>
          </Button>
          <Button asChild>
            <Link href={ROUTES.REGISTER}>Start free</Link>
          </Button>
        </div>
      </div>

      <div className="border-t border-border/60 md:hidden">
        <div className="page-container flex items-center gap-3 overflow-x-auto py-2">
          <LandingAudienceTabs audience={audience} className="shrink-0" />
          {navLinks.map(({ label, href }) => (
            <a
              className="flex min-h-11 shrink-0 items-center px-2 text-sm font-medium text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring lg:hidden"
              href={href}
              key={href}
            >
              {label}
            </a>
          ))}
        </div>
      </div>
    </header>
  );
}
