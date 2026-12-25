import { Building2 } from "lucide-react";

import { logoutAction } from "@/app/actions/logout-action";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getI18n } from "@/lib/server/i18n";

interface SuspendedOrgNoticeProps {
  orgName: string;
  status: string;
}

export async function SuspendedOrgNotice({ orgName, status }: SuspendedOrgNoticeProps) {
  const { t } = await getI18n();
  const deleted = status === "archived";
  return (
    <main className="page-container-sm flex min-h-dvh flex-col items-center justify-center gap-4 text-center">
      <Building2 aria-hidden className="h-10 w-10 text-muted-foreground" />
      <h1 className="page-title">{deleted ? t("{name} has been deleted", { name: orgName }) : t("{name} is suspended", { name: orgName })}</h1>
      <p className="text-sm text-muted-foreground">
        {deleted
          ? t("This organization was removed by the platform. Your work is kept; contact your organization's administrator or support to have it restored.")
          : t("Access is paused by the platform. Your work is kept and returns when the organization is restored. Contact your organization's administrator or support.")}
      </p>
      <form action={logoutAction}>
        <Button type="submit" variant="outline">{t("Sign out")}</Button>
      </form>
    </main>
  );
}
