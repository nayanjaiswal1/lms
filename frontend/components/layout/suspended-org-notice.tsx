import { Building2 } from "lucide-react";

import { logoutAction } from "@/app/actions/logout-action";
import { Button } from "@nayanjaiswal1/kit/ui/button";

interface SuspendedOrgNoticeProps {
  orgName: string;
  /** "archived" is an organization the platform has deleted and may still restore. */
  status: string;
}

/** Shown instead of the app when every organization the user belongs to is blocked by the platform. */
export function SuspendedOrgNotice({ orgName, status }: SuspendedOrgNoticeProps) {
  const deleted = status === "archived";
  return (
    <main className="page-container-sm flex min-h-dvh flex-col items-center justify-center gap-4 text-center">
      <Building2 aria-hidden className="h-10 w-10 text-muted-foreground" />
      <h1 className="page-title">{deleted ? `${orgName} has been deleted` : `${orgName} is suspended`}</h1>
      <p className="text-sm text-muted-foreground">
        {deleted
          ? "This organization was removed by the platform. Your work is kept; contact your organization's administrator or support to have it restored."
          : "Access is paused by the platform. Your work is kept and returns when the organization is restored. Contact your organization's administrator or support."}
      </p>
      <form action={logoutAction}>
        <Button type="submit" variant="outline">Sign out</Button>
      </form>
    </main>
  );
}
