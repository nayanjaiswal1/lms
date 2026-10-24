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
      <div className="ai-surface flex w-full items-start gap-3 rounded-lg p-4 lg:w-80">
        <Sparkles aria-hidden className="mt-0.5 h-5 w-5 shrink-0 text-ai" />
        <div className="min-w-0 flex-1 space-y-3">
          <div className="space-y-1">
            <p className="text-sm font-semibold text-foreground">Connect with Claude</p>
            <p className="text-xs text-muted-foreground">Use your own Claude or ChatGPT with your MindForge progress.</p>
          </div>
          <Button asChild size="sm" variant="outline">
            <Link href={ROUTES.SETTINGS_INTEGRATIONS}>Connect</Link>
          </Button>
        </div>
        <Button aria-label="Dismiss" className="-mr-2 -mt-2 h-8 w-8" size="icon" variant="ghost" onClick={() => setDismissed(true)}>
          <X aria-hidden className="h-4 w-4" />
        </Button>
      </div>
    </AccessGate>
  );
}
