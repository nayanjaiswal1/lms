"use client";

import { useState } from "react";
import { X } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import { McpOnboardButton } from "@/components/settings/mcp-onboard-button";

interface AIConnectorNudgeProps {
  hasConnection: boolean;
}

// A one-click nudge for students who have never connected an AI: the pill copies a setup prompt for their AI tool (same button as Settings →
// Integrations). Only relevant when the org has the AI Connector feature on
// (AccessGate) and the student hasn't connected one yet. Dismissal is
// per-render only (no persistence) — it naturally stops showing the moment
// the student actually connects, which is the state that matters; a
// localStorage-backed "never show again" would need a client-only read that
// mismatches server-rendered HTML on first paint, not worth it for a nudge.
export function AIConnectorNudge({ hasConnection }: AIConnectorNudgeProps) {
  const [dismissed, setDismissed] = useState(false);

  if (hasConnection || dismissed) return null;

  return (
    <AccessGate feature={FEATURES.AI_CONNECTOR} mode="hide">
      <div className="inline-flex items-center rounded-full border border-input bg-background">
        <McpOnboardButton className="border-0 bg-transparent" />
        <Button aria-label="Dismiss" className="mr-1 h-6 w-6 rounded-full bg-muted transition-colors duration-fast ease-smooth hover:bg-foreground hover:text-background" size="icon" variant="ghost" onClick={() => setDismissed(true)}>
          <X aria-hidden className="h-3.5 w-3.5" />
        </Button>
      </div>
    </AccessGate>
  );
}
