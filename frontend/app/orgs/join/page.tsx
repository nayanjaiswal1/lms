import type { Metadata } from "next";
import { JoinOrgForm } from "@/app/orgs/join/join-org-form";
import { InviteNextSteps } from "@/components/shared/invite-next-steps";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Join organization" };

interface JoinOrgPageProps {
  searchParams: Promise<{ token?: string }>;
}

export default async function JoinOrgPage({ searchParams }: JoinOrgPageProps) {
  const { token } = await searchParams;

  return (
    <main className="flex min-h-dvh items-center justify-center p-4">
      <div className="card-base flex w-full max-w-sm flex-col gap-4 p-8">
        {token ? (
          <JoinOrgForm token={token} />
        ) : (
          <p className="text-center text-muted-foreground">
            This invite link is incomplete. Open it again from your email, or ask the person who invited you to send a
            new one.
          </p>
        )}
        <InviteNextSteps returnTo={token ? `${ROUTES.ORG_JOIN}?token=${encodeURIComponent(token)}` : ROUTES.ORG_JOIN} />
      </div>
    </main>
  );
}
