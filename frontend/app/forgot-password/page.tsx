import type { Metadata } from "next";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { ForgotPasswordForm } from "@/app/forgot-password/forgot-password-form";
import ROUTES from "@/lib/routes";
import { getCaptchaSiteKey } from "@/lib/server/captcha";

export const metadata: Metadata = {
  title: "Forgot password",
  description: "Reset your MindForge account password.",
};

// The captcha setting is read from the live backend; the image build has none to prerender against.
export const dynamic = "force-dynamic";

export default async function ForgotPasswordPage() {
  const captchaSiteKey = await getCaptchaSiteKey();

  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel="Sign in"
      alternatePrompt="Remembered it?"
      description="Enter your email and we'll send you a link to reset it."
      title="Forgot your password?"
    >
      <ForgotPasswordForm captchaSiteKey={captchaSiteKey} />
    </AuthPageShell>
  );
}
