import type { Metadata } from "next";
import Link from "next/link";
import { headers } from "next/headers";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { GoBackButton } from "@/components/shared/go-back-button";
import { NotFoundIllustration } from "@nayanjaiswal1/kit/ui/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";
import { REQUEST_PATH_HEADER } from "@/lib/constants";
import { getCurrentOrgBranding } from "@/lib/orgs/server";
import { getCurrentUser } from "@/lib/server/auth";
import ROUTES, { homeHref } from "@/lib/routes";
import { safeNextPath } from "@/lib/utils";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getI18n()).t("Page not found") };
}

export default async function NotFound() {
  const { t } = await getI18n();
  const title = t("Page not found");
  const [user, branding, requested] = await Promise.all([
    getCurrentUser().catch(() => null),
    getCurrentOrgBranding().catch(() => ({ name: null })),
    headers().then((h) => safeNextPath(h.get(REQUEST_PATH_HEADER))),
  ]);
  const signIn = requested ? `${ROUTES.LOGIN}?next=${encodeURIComponent(requested)}` : ROUTES.LOGIN;

  return (
    <>
      <title>{`${title} | ${branding.name || "MindForge"}`}</title>
      <StatusPage
        brand
        actions={
          <>
            <GoBackButton />
            {!user && (
              <Button asChild variant="outline">
                <Link href={signIn}>{t("Sign in")}</Link>
              </Button>
            )}
            <Button asChild>
              <Link href={user ? homeHref(user.default_landing_page) : ROUTES.HOME}>{t("Back to home")}</Link>
            </Button>
          </>
        }
        code="404"
        description={
          user
            ? t("The page you’re looking for doesn’t exist or has moved.")
            : t("The page you’re looking for doesn’t exist or has moved. If it’s private, sign in to see it.")
        }
        illustration={<NotFoundIllustration />}
        title={title}
      />
    </>
  );
}
