import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { CheckCircle2 } from "lucide-react";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { LoginForm } from "@/components/auth/login-form";
import { IconMessage } from "@/components/shared/icon-message";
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

  // Cookie presence is not a session: a revoked/rotated-secret token still
  // passes the proxy's expiry check, and /dashboard bounces it back here.
  // Only redirect when the backend actually resolves the user.
  // ?add=1 is "add another account": a signed-in user stays to sign in as someone else.
  const adding = params.add === "1";
  const user = await getCurrentUser();
  if (!adding && user) {
    redirect(safeNextPath(params.next) ?? ROUTES.DASHBOARD);
  }

  const verified = params.verified === "1";
  const reset = params.reset === "1";

  const captchaSiteKey = await getCaptchaSiteKey();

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
