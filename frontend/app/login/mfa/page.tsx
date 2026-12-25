import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { MfaStepForm } from "@/components/auth/mfa-step-form";
import { readMfaChallenge } from "@/lib/server/mfa-challenge";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return { title: t("Two-factor authentication"), description: t("Confirm it's you to finish signing in to MindForge.") };
}

export default async function LoginMfaPage() {
  const { t } = await getI18n();
  const challenge = await readMfaChallenge();
  if (!challenge) redirect(ROUTES.LOGIN);

  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel={t("Back to sign in")}
      alternatePrompt={t("Wrong account?")}
      description={
        challenge.enroll
          ? t("Your role requires two-factor authentication. Set it up to continue.")
          : t("Enter the code from your authenticator app to finish signing in.")
      }
      title={challenge.enroll ? t("Set up two-factor authentication") : t("Two-factor authentication")}
    >
      <MfaStepForm enroll={challenge.enroll} />
    </AuthPageShell>
  );
}
