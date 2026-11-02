import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { AuthPageShell } from "@/components/auth/auth-page-shell";
import { RegisterForm } from "@/components/auth/register-form";
import { RequestAccessForm } from "@/components/auth/request-access-form";
import { pageMeta } from "@/lib/seo";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { getSignupMode } from "@/lib/server/signup";

export const metadata: Metadata = pageMeta("Create an account", "Create your MindForge account and start learning.");
// The form depends on the live sign-up mode; the image build has no backend to prerender against.
export const dynamic = "force-dynamic";

export default async function RegisterPage() {
  // A signed-in visitor has nothing to register; same rule as /login.
  if (await getCurrentUser()) redirect(ROUTES.DASHBOARD);

  if ((await getSignupMode()) === "closed") {
    return (
      <AuthPageShell
        alternateHref={ROUTES.LOGIN}
        alternateLabel="Sign in"
        alternatePrompt="Already have an account?"
        description="MindForge is a private learning project. New accounts are by invitation; ask for one below."
        title="Request access"
      >
        <RequestAccessForm />
        {/* Invited and allowlisted people still create their account here; the backend decides. */}
        <details className="group">
          <summary className="divider-label cursor-pointer list-none">Have an invite? Create your account</summary>
          <div className="mt-6">
            <RegisterForm />
          </div>
        </details>
      </AuthPageShell>
    );
  }

  return (
    <AuthPageShell
      alternateHref={ROUTES.LOGIN}
      alternateLabel="Sign in"
      alternatePrompt="Already have an account?"
      description="Create an account and turn what you learn into lasting skill."
      title="Start forging your path"
    >
      <RegisterForm />
    </AuthPageShell>
  );
}
