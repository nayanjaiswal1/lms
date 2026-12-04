import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { BrandMark } from "@/components/shared/brand-mark";
import { LandingFooter } from "@/components/landing/landing-footer";
import ROUTES from "@/lib/routes";

/** The slim shell a signed-out visitor gets on /paths pages: brand, catalogue link, sign in / up; no app navigation. */
export function PublicShell({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <a className="sr-only focus:not-sr-only focus:p-3" href="#main-content">
        Skip to content
      </a>
      <header className="border-b border-border">
        <nav aria-label="Main" className="page-container flex items-center justify-between gap-3 py-3">
          <div className="flex items-center gap-4">
            <Link aria-label="MindForge home" href={ROUTES.HOME}>
              <BrandMark nameClassName="sr-only sm:not-sr-only" />
            </Link>
            <Link className="text-sm font-medium text-muted-foreground hover:text-foreground" href={ROUTES.PATHS}>
              Paths
            </Link>
          </div>
          <div className="flex items-center gap-2">
            <Button asChild size="sm" variant="ghost">
              <Link href={ROUTES.LOGIN}>Sign in</Link>
            </Button>
            <Button asChild size="sm">
              <Link href={ROUTES.REGISTER}>Sign up free</Link>
            </Button>
          </div>
        </nav>
      </header>
      <div className="flex-1 pb-28 pt-6" id="main-content">
        {children}
      </div>
      <LandingFooter />
    </div>
  );
}
