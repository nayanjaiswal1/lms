import { LandingFooter } from "@/components/landing/landing-footer";
import { LandingHeader } from "@/components/landing/landing-header";
import ROUTES from "@/lib/routes";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/layout/skip-to-content";

const PUBLIC_LINKS = [
  { label: "Courses", href: ROUTES.COURSES },
  { label: "Paths", href: ROUTES.PATHS },
] as const;

export function PublicShell({ children, signedIn = false }: { children: React.ReactNode; signedIn?: boolean }) {
  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <SkipToContent />
      <LandingHeader navLinks={PUBLIC_LINKS} signedIn={signedIn} />
      <main className="flex-1 pb-28 pt-6 focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>
        {children}
      </main>
      <LandingFooter />
    </div>
  );
}
