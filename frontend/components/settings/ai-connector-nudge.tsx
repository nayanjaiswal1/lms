"use client";

import { useState } from "react";
import Link from "next/link";
import { X, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";

interface AIConnectorNudgeProps {
  hasConnection: boolean;
}

// A nudge pointing students who've never connected an AI toward Settings →
// Integrations. Only relevant when the org has the AI Connector feature on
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
      <div className="ai-surface relative flex w-full flex-col gap-1 rounded-lg p-3 pr-9 sm:w-96">
        <Button
          aria-label="Dismiss"
          className="absolute right-0.5 top-0.5 h-7 w-7"
          size="icon"
          variant="ghost"
          onClick={() => setDismissed(true)}
        >
          <X aria-hidden className="h-3.5 w-3.5" />
        </Button>
        <p className="flex items-center gap-2 text-sm font-semibold text-foreground">
          <Sparkles aria-hidden className="h-4 w-4 shrink-0 text-ai" />
          Connect with Claude
        </p>
        <p className="text-xs text-muted-foreground">Use your own Claude or ChatGPT with your MindForge progress.</p>
        <Button asChild className="h-auto self-start p-0 text-xs" size="sm" variant="link">
          <Link href={ROUTES.SETTINGS_INTEGRATIONS}>Connect</Link>
        </Button>
      </div>
    </AccessGate>
  );
}
