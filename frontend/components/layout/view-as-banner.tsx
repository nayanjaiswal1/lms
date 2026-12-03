import { Eye } from "lucide-react";

import { ViewAsExitButton } from "@/components/layout/view-as-exit-button";
import { formatDateTime } from "@/lib/tickets/format";

interface ViewAsBannerProps {
  userId: string;
  name: string;
  email: string;
  reason: string;
  expiresAt: string;
}

/** Permanent strip across the app while a platform owner views an account read-only. */
export function ViewAsBanner({ userId, name, email, reason, expiresAt }: ViewAsBannerProps) {
  return (
    <output
      className="sticky top-0 z-sticky flex flex-wrap items-center justify-between gap-2 bg-primary px-4 py-2 text-sm text-primary-foreground"
    >
      <p className="flex min-w-0 items-center gap-2">
        <Eye aria-hidden className="h-4 w-4 shrink-0" />
        <span className="min-w-0 break-words">
          Viewing {name} ({email}) read-only until {formatDateTime(expiresAt)}. Reason: {reason}
        </span>
      </p>
      <ViewAsExitButton userId={userId} />
    </output>
  );
}
