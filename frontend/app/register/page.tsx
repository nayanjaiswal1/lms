import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { RegisterForm } from "@/components/auth/register-form";
import { RequestAccessForm } from "@/components/auth/request-access-form";
import { pageMeta } from "@/lib/seo";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { getCaptchaSiteKey } from "@/lib/server/captcha";
import { getSignupMode } from "@/lib/server/signup";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return pageMeta(t("Create an account"), t("Create your MindForge account and start learning."));
}
export const dynamic = "force-dynamic";

export default async function RegisterPage() {
  const { t } = await getI18n();
  if (await getCurrentUser()) redirect(ROUTES.DASHBOARD);

  const [signupMode, captchaSiteKey] = await Promise.all([getSignupMode(), getCaptchaSiteKey()]);

  if (signupMode === "closed") {
    return (
      <AuthPageShell
        alternateHref={ROUTES.LOGIN}
        alternateLabel={t("Sign in")}
        alternatePrompt={t("Already have an account?")}
        description={t("MindForge is a private learning project. New accounts are by invitation; ask for one below.")}
        title={t("Request access")}
      >
        <RequestAccessForm captchaSiteKey={captchaSiteKey} />
        <details className="group">
          <summary className="divider-label cursor-pointer list-none">{t("Have an invite? Create your account")}</summary>
          <div className="mt-6">
            <RegisterForm captchaSiteKey={captchaSiteKey} />
          </div>
        </details>
      </AuthPageShell>
    );
  }

  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel={t("Sign in")}
      alternatePrompt={t("Already have an account?")}
      description={t("Create an account and turn what you learn into lasting skill.")}
      title={t("Start forging your path")}
    >
      <RegisterForm captchaSiteKey={captchaSiteKey} />
    </AuthPageShell>
  );
}
