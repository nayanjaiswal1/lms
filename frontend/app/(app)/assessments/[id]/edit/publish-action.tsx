"use client";

import * as React from "react";
import { useSelectedLayoutSegment } from "next/navigation";
import { toast } from "sonner";
import { Rocket } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { publishAssessmentAction } from "@/app/(app)/assessments/actions";

interface PublishActionProps {
  assessmentId: string;
  isDraft: boolean;
  attachedCount: number;
}

// Rendered directly by layout.tsx (not portaled) so it stays in the
// server-rendered header on first paint — no client-only mount guard needed.
export function PublishAction({ assessmentId, isDraft, attachedCount }: PublishActionProps) {
  const segment = useSelectedLayoutSegment();
  const [busy, setBusy] = React.useState(false);

  if (!isDraft || segment !== null) return null;

  const publish = async () => {
    setBusy(true);
    const res = await publishAssessmentAction(assessmentId);
    setBusy(false);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Assessment published.");
  };

  return (
    <Button disabled={busy || attachedCount === 0} onClick={publish}>
      <Rocket /> Publish
    </Button>
  );
}
