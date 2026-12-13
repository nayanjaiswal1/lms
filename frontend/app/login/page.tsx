import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { CheckCircle2 } from "lucide-react";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { LoginForm } from "@/components/auth/login-form";
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message";
import { ACCOUNT_COPY } from "@/lib/accounts";
import { pageMeta } from "@/lib/seo";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { getCaptchaSiteKey } from "@/lib/server/captcha";
import { safeNextPath } from "@/lib/utils";

export const metadata: Metadata = pageMeta("Sign in", "Sign in to your MindForge account to continue learning.");

interface LoginPageProps {
  searchParams: Promise<{ verified?: string; reset?: string; error?: string; next?: string; add?: string }>;
}

export default async function LoginPage({ searchParams }: LoginPageProps) {
  const params = await searchParams;

  const adding = params.add === "1";
  const [user, captchaSiteKey] = await Promise.all([getCurrentUser(), getCaptchaSiteKey()]);
  if (!adding && user) {
    redirect(safeNextPath(params.next) ?? ROUTES.DASHBOARD);
  }

  const verified = params.verified === "1";
  const reset = params.reset === "1";

  return (
    <AuthPageShell
      alternateHref={adding ? ROUTES.DASHBOARD : ROUTES.REGISTER}
      alternateLabel={adding ? ACCOUNT_COPY.addCancel : "Create an account"}
      alternatePrompt={adding ? ACCOUNT_COPY.addCancelPrompt : "New to MindForge?"}
      description={
        adding && user
          ? `${ACCOUNT_COPY.addSignedInAs(user.name)} ${ACCOUNT_COPY.addDescription}`
          : "Sign in to continue forging your knowledge."
      }
      footerExtra={
        adding ? undefined : (
          <p>
            Just exploring?{" "}
            <Link className="font-medium" href={ROUTES.DEMO}>
              Try demo →
            </Link>
          </p>
        )
      }
      title={adding ? ACCOUNT_COPY.addTitle : "Welcome back"}
    >
      {verified && (
        <IconMessage icon={CheckCircle2} tone="success">
          Email verified! Sign in to continue.
        </IconMessage>
      )}
      {reset && (
        <IconMessage icon={CheckCircle2} tone="success">
          Password updated! Sign in with your new password.
        </IconMessage>
      )}
      <LoginForm adding={adding} captchaSiteKey={captchaSiteKey} next={params.next} oauthError={params.error} />
    </AuthPageShell>
  );
}
