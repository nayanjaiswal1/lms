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
      <div className="ai-surface relative flex w-full flex-col items-start justify-between gap-3 rounded-lg p-4 sm:aspect-square sm:w-52">
        <Button
          aria-label="Dismiss"
          className="absolute right-1 top-1 h-8 w-8"
          size="icon"
          variant="ghost"
          onClick={() => setDismissed(true)}
        >
          <X aria-hidden className="h-4 w-4" />
        </Button>
        <Sparkles aria-hidden className="h-5 w-5 text-ai" />
        <div className="space-y-1">
          <p className="text-sm font-semibold text-foreground">Connect with Claude</p>
          <p className="text-xs text-muted-foreground">Use your own Claude or ChatGPT with your progress.</p>
        </div>
        <Button asChild className="self-end" size="sm" variant="outline">
          <Link href={ROUTES.SETTINGS_INTEGRATIONS}>Connect</Link>
        </Button>
      </div>
    </AccessGate>
  );
}
