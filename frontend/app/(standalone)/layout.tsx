import Link from "next/link";
import { BrandMark } from "@/components/shared/brand-mark";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/layout/skip-to-content";
import { getCurrentUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

export default async function StandaloneLayout({ children }: { children: React.ReactNode }) {
  const user = await getCurrentUser();
  return (
    <>
      <SkipToContent />
      <header className="safe-top box-content flex h-(--header-height) items-center justify-between gap-3 border-b border-border bg-background px-4 print:hidden sm:px-6">
        <Link aria-label="Back to dashboard" href={ROUTES.DASHBOARD}>
          <BrandMark nameClassName="sr-only sm:not-sr-only" />
        </Link>
        {user && <TopUserMenu user={user} />}
      </header>
      <main className="min-h-[calc(100dvh-var(--header-height))] focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>
        {children}
      </main>
    </>
  );
}
