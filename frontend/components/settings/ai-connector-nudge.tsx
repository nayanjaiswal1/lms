"use client";

import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import { McpOnboardButton } from "@/components/settings/mcp-onboard-button";
import { useI18n } from "@/lib/i18n/context";

interface AIConnectorNudgeProps {
  hasConnection: boolean;
}

export function AIConnectorNudge({ hasConnection }: AIConnectorNudgeProps) {
  const { t } = useI18n();
  const [dismissed, setDismissed] = useState(false);

  if (hasConnection || dismissed) return null;

  return (
    <AccessGate feature={FEATURES.AI_CONNECTOR} mode="hide">
      <div className="inline-flex items-center rounded-full border border-input bg-background">
        <McpOnboardButton className="border-0 bg-transparent" />
        <Button aria-label={t("Dismiss")} className="me-1 h-6 w-6 rounded-full bg-muted transition-colors duration-fast ease-smooth hover:bg-foreground hover:text-background" size="icon" variant="ghost" onClick={() => setDismissed(true)}>
          <X aria-hidden className="h-3.5 w-3.5" />
        </Button>
      </div>
    </AccessGate>
  );
}
