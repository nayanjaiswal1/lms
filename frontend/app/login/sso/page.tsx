import type { Metadata } from "next";
import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { SSOStartForm } from "@/components/auth/sso-start-form";
import { pageMeta } from "@/lib/seo";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = pageMeta("Sign in with SSO", "Sign in through your organization.");

export default function SSOLoginPage() {
  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel="Sign in another way"
      alternatePrompt="No single sign-on?"
      description="Enter your work email. We send you to your organization's sign-in page."
      title="Single sign-on"
    >
      <SSOStartForm />
    </AuthPageShell>
  );
}
