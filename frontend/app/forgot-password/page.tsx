import type { Metadata } from "next";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { ForgotPasswordForm } from "@/app/forgot-password/forgot-password-form";
import ROUTES from "@/lib/routes";
import { getCaptchaSiteKey } from "@/lib/server/captcha";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return { title: t("Forgot password"), description: t("Reset your MindForge account password.") };
}

export const dynamic = "force-dynamic";

export default async function ForgotPasswordPage() {
  const { t } = await getI18n();
  const captchaSiteKey = await getCaptchaSiteKey();

  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel={t("Sign in")}
      alternatePrompt={t("Remembered it?")}
      description={t("Enter your email and we'll send you a link to reset it.")}
      title={t("Forgot your password?")}
    >
      <ForgotPasswordForm captchaSiteKey={captchaSiteKey} />
    </AuthPageShell>
  );
}
