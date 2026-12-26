import type { Metadata } from "next";
import { MailOpen } from "lucide-react";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { VerifyEmailForm } from "@/app/verify-email/verify-form";
import { VerifyEmailAutoSubmit } from "@/app/verify-email/auto-submit";
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return { title: t("Verify your email"), description: t("Check your inbox and enter your 6-digit verification code.") };
}

interface VerifyEmailPageProps {
  searchParams: Promise<{ email?: string; token?: string }>;
}

export default async function VerifyEmailPage({ searchParams }: VerifyEmailPageProps) {
  const { t } = await getI18n();
  const params = await searchParams;
  const email = params.email ?? "";
  const token = params.token;

  const description = email
    ? t("We sent a 6-digit code to {email}. Enter it below, or open the link in the email.", { email })
    : t("Enter your email and the 6-digit code we sent you.");

  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel={t("Sign in")}
      alternatePrompt={t("Already verified?")}
      description={description}
      title={t("Verify your email")}
    >
      <div className="flex flex-col gap-6">
        <IconMessage
          className="rounded-lg border border-border bg-muted p-4 text-muted-foreground"
          icon={MailOpen}
          iconClassName="text-primary"
          size="md"
          variant="plain"
        >
          {t("Check your spam folder if you don't see the email within a minute.")}
        </IconMessage>

        {token ? (
          <VerifyEmailAutoSubmit email={email} token={token} />
        ) : (
          <VerifyEmailForm email={email} />
        )}

      </div>
    </AuthPageShell>
  );
}
