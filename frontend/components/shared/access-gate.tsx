"use client";

import { Lock } from "lucide-react";
import Link from "next/link";
import { useIsOrgFeatureEnabled, useIsEntitled, useLockedInfo } from "@/lib/feature-context";
import { FEATURE_META, type Feature } from "@/lib/features";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";
import { useI18n } from "@/lib/i18n/context";

type GateMode = "lock" | "badge" | "hide";

interface AccessGateProps {
  feature:   Feature;
  children:  React.ReactNode;
  mode?:     GateMode;
  className?: string;
  collapsed?: boolean;
}

export function AccessGate({ feature, children, mode = "lock", className, collapsed = false }: AccessGateProps) {
  const orgEnabled  = useIsOrgFeatureEnabled(feature);
  const entitled    = useIsEntitled(feature);
  const lockedInfo  = useLockedInfo(feature);

  if (!orgEnabled) return null;

  if (entitled) return <>{children}</>;

  if (mode === "hide") return null;

  if (mode === "badge") {
    if (collapsed) return <>{children}</>;
    return (
      <span className="flex w-full items-center gap-2">
        {children}
        <UnlockBadge lockedInfo={lockedInfo} />
      </span>
    );
  }

  return (
    <div className={cn("relative", className)}>
      <div aria-hidden inert className="pointer-events-none select-none blur-sm opacity-40">
        {children}
      </div>
      <LockOverlay feature={feature} lockedInfo={lockedInfo} />
    </div>
  );
}

interface LockOverlayProps {
  feature:    Feature;
  lockedInfo: ReturnType<typeof useLockedInfo>;
}

function LockOverlay({ feature, lockedInfo }: LockOverlayProps) {
  const { t, text } = useI18n();
  const meta = FEATURE_META[feature];

  const reason   = lockedInfo?.reason ? text(lockedInfo.reason) : t("{name} is not included in your current plan", { name: text(meta.label) });
  const ctaLabel = text(lockedInfo?.cta_label ?? "Unlock this feature");

  return (
    <div className="absolute inset-0 flex-center flex-col gap-3 rounded-lg bg-background/80 backdrop-blur-sm">
      <div className="flex-center h-10 w-10 rounded-full bg-muted">
        <Lock aria-hidden className="h-5 w-5 text-muted-foreground" />
      </div>
      <div className="text-center px-4">
        <p className="text-sm font-medium">{text(meta.label)}</p>
        <p className="text-xs text-muted-foreground mt-0.5">{reason}</p>
      </div>
      <Button asChild size="sm">
        <Link href={`${ROUTES.BILLING}?feature=${feature}`}>{ctaLabel}</Link>
      </Button>
    </div>
  );
}

function UnlockBadge({ lockedInfo }: { lockedInfo: ReturnType<typeof useLockedInfo> }) {
  const { t } = useI18n();
  const label = lockedInfo?.unlock_via === "addon" ? t("Add-on") : t("Upgrade");
  return (
    <Badge
      className="shrink-0 badge-info text-xs px-1.5 py-0 h-4 uppercase tracking-wider"
      variant="outline"
    >
      {label}
    </Badge>
  );
}
