import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { BrandMark } from "@/components/shared/brand-mark";
import { LandingFooter } from "@/components/landing/landing-footer";
import ROUTES from "@/lib/routes";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/layout/skip-to-content";
import { getI18n } from "@/lib/server/i18n";

export async function PublicShell({ children, signedIn = false }: { children: React.ReactNode; signedIn?: boolean }) {
  const { t } = await getI18n();
  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <SkipToContent />
      <header className="border-b border-border">
        <nav aria-label={t("Main")} className="page-container flex items-center justify-between gap-3 py-3">
          <div className="flex items-center gap-4">
            <Link aria-label={t("MindForge home")} href={ROUTES.HOME}>
              <BrandMark nameClassName="sr-only sm:not-sr-only" />
            </Link>
            <Link className="text-sm font-medium text-muted-foreground hover:text-foreground" href={ROUTES.PATHS}>
              {t("Paths")}
            </Link>
          </div>
          {signedIn ? (
            <Button asChild size="sm" variant="outline">
              <Link href={ROUTES.DASHBOARD}>{t("Back to dashboard")}</Link>
            </Button>
          ) : (
            <div className="flex items-center gap-2">
              <Button asChild size="sm" variant="ghost">
                <Link href={ROUTES.LOGIN}>{t("Sign in")}</Link>
              </Button>
              <Button asChild size="sm">
                <Link href={ROUTES.REGISTER}>{t("Sign up free")}</Link>
              </Button>
            </div>
          )}
        </nav>
      </header>
      <main className="flex-1 pb-28 pt-6 focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>
        {children}
      </main>
      <LandingFooter />
    </div>
  );
}
