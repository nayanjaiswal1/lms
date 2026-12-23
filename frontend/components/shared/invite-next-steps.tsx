import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ADD_ACCOUNT_PARAM } from "@/lib/accounts";
import ROUTES from "@/lib/routes";

interface InviteNextStepsProps {
  returnTo: string;
}

export function InviteNextSteps({ returnTo }: InviteNextStepsProps) {
  const switchHref = `${ROUTES.LOGIN}?${ADD_ACCOUNT_PARAM}=1&next=${encodeURIComponent(returnTo)}`;
  return (
    <div className="flex flex-col gap-2 border-t border-border pt-4 text-center text-sm text-muted-foreground">
      <p>Invite sent to another email? Sign in with that account, or carry on without it.</p>
      <div className="flex flex-wrap justify-center gap-2">
        <Button asChild size="sm" variant="outline">
          <a href={switchHref}>Use another account</a>
        </Button>
        <Button asChild size="sm" variant="ghost">
          <Link href={ROUTES.DASHBOARD}>Go to dashboard</Link>
        </Button>
      </div>
    </div>
  );
}
