import { cookies } from "next/headers";
import { X } from "lucide-react";

import { dismissSiteBannerAction } from "@/app/actions/site-banner-action";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getSiteStatus } from "@/lib/server/site-status";
import { BANNER_DISMISSED_COOKIE, type BannerSeverity } from "@/lib/site-status";
import { cn } from "@/lib/utils";
import { getI18n } from "@/lib/server/i18n";

const SEVERITY_STYLE: Record<BannerSeverity, string> = {
  info: "bg-muted text-foreground border-b border-border",
  warn: "bg-warning text-warning-foreground",
  critical: "bg-destructive text-destructive-foreground",
};

export async function SiteBanner() {
  const status = await getSiteStatus();
  if (!status) return null;

  if (status.maintenance.enabled) {
    return <Strip severity="critical" message={status.maintenance.message} />;
  }
  const { banner } = status;
  if (!banner) return null;
  if (banner.dismissible && (await cookies()).get(BANNER_DISMISSED_COOKIE)?.value === banner.version) return null;
  return (
    <Strip
      dismissVersion={banner.dismissible ? banner.version : undefined}
      message={banner.message}
      severity={banner.severity}
    />
  );
}

interface StripProps {
  severity: BannerSeverity;
  message: string;
  dismissVersion?: string;
}

async function Strip({ severity, message, dismissVersion }: StripProps) {
  const { t } = await getI18n();
  return (
    <div
      className={cn("sticky top-0 z-sticky flex items-center justify-between gap-2 px-4 py-2 text-sm", SEVERITY_STYLE[severity])}
      role={severity === "critical" ? "alert" : "status"}
    >
      <p className="min-w-0 break-words">{message}</p>
      {dismissVersion && (
        <form action={dismissSiteBannerAction.bind(null, dismissVersion)}>
          <Button aria-label={t("Dismiss notice")} className="touch-target shrink-0" size="icon" type="submit" variant="ghost">
            <X aria-hidden className="h-4 w-4" />
          </Button>
        </form>
      )}
    </div>
  );
}
