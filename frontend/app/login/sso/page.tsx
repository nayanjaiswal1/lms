import type { Metadata } from "next";
import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { SSOStartForm } from "@/components/auth/sso-start-form";
import { pageMeta } from "@/lib/seo";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return pageMeta(t("Sign in with SSO"), t("Sign in through your organization."));
}

export default async function SSOLoginPage() {
  const { t } = await getI18n();
  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel={t("Sign in another way")}
      alternatePrompt={t("No single sign-on?")}
      description={t("Enter your work email. We send you to your organization's sign-in page.")}
      title={t("Single sign-on")}
    >
      <SSOStartForm />
    </AuthPageShell>
  );
}
