import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { ShieldCheck } from "lucide-react";

import { getCurrentUser } from "@/lib/server/auth";
import { apiGet } from "@/lib/server/api";
import { safeNextPath } from "@/lib/utils";
import ROUTES from "@/lib/routes";
import { AcceptLegalForm } from "@/app/legal/accept/accept-legal-form";
import { AuthBrandPanel } from "@/components/auth/auth-brand-panel";
import { BrandMark } from "@/components/shared/brand-mark";

export const metadata: Metadata = {
  title: "Review our updated policies",
};

interface LegalAcceptPageProps {
  searchParams: Promise<{ next?: string }>;
}

// Outside the component so the render stays pure (react-hooks/purity).
function copyrightYear(): number {
  return new Date().getFullYear();
}

export default async function LegalAcceptPage({ searchParams }: LegalAcceptPageProps) {
  const user = await getCurrentUser();
  if (!user) redirect(ROUTES.LOGIN);

  const { next } = await searchParams;
  const status = await apiGet<{ needs_acceptance: string[] }>("/api/legal/status");
  const needsTerms = status.needs_acceptance.includes("terms");
  const needsPrivacy = status.needs_acceptance.includes("privacy");

  if (!needsTerms && !needsPrivacy) {
    redirect(safeNextPath(next) ?? ROUTES.DASHBOARD);
  }

  return (
    <main className="grid min-h-dvh lg:h-dvh lg:grid-cols-2 lg:overflow-hidden">
      <AuthBrandPanel />

      <section className="flex min-h-dvh flex-col gap-10 px-6 py-8 sm:px-10 lg:min-h-0 lg:overflow-y-auto lg:px-16">
        <header className="flex items-center">
          <Link
            aria-label="Home"
            className="text-foreground hover:no-underline lg:invisible"
            href={ROUTES.HOME}
          >
            <BrandMark />
          </Link>
        </header>

        <div className="m-auto flex w-full max-w-sm flex-col gap-8">
          <div className="flex flex-col gap-3 text-center sm:text-left">
            <span className="flex-center size-11 self-center rounded-lg bg-primary/10 text-primary sm:self-start">
              <ShieldCheck aria-hidden className="size-6" />
            </span>
            <h1>We&apos;ve updated our policies</h1>
            <p className="text-muted-foreground">
              {user.name ? `Hi ${user.name.split(" ")[0]}, a` : "A"} quick review is needed before
              you continue. It takes less than a minute.
            </p>
          </div>

          <AcceptLegalForm needsPrivacy={needsPrivacy} needsTerms={needsTerms} next={next} />

          <p className="text-center text-xs text-muted-foreground sm:text-left">
            Your data stays yours. Read the full documents any time from the footer.
          </p>
        </div>

        <footer className="text-center text-xs text-muted-foreground sm:text-left">
          © {copyrightYear()} MindForge. All rights reserved.
        </footer>
      </section>
    </main>
  );
}
