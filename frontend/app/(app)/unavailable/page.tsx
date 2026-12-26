import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { GoBackButton } from "@/components/shared/go-back-button";
import { NotFoundIllustration } from "@nayanjaiswal1/kit/ui/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";
import { getUnavailableNotice } from "@/lib/server/unavailable";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getI18n()).t("Not available"), robots: { index: false, follow: false } };
}

export default async function UnavailablePage({ searchParams }: { searchParams: Promise<{ reason?: string; feature?: string }> }) {
  const { t, text } = await getI18n();
  const { reason, feature } = await searchParams;
  const notice = await getUnavailableNotice(reason, feature);
  const action = notice.action ?? { label: "Go to dashboard", href: ROUTES.DASHBOARD };
  return (
    <StatusPage
      actions={
        <>
          <GoBackButton />
          <Button asChild>
            <Link href={action.href}>{text(action.label)}</Link>
          </Button>
        </>
      }
      description={notice.description}
      illustration={<NotFoundIllustration />}
      title={t("Not available for your account")}
    />
  );
}
