"use client";

import * as React from "react";
import { UploadCloud } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { runProjectTemplateSyncAction } from "@/lib/workspace/project-actions";

interface TemplateSyncButtonProps {
  assignmentId: string;
}

export function TemplateSyncButton({ assignmentId }: TemplateSyncButtonProps) {
  const [pending, setPending] = React.useState(false);

  async function handleSync() {
    setPending(true);
    const result = await runProjectTemplateSyncAction(assignmentId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Template sync started — merge requests will appear on each team's project.");
  }

  return (
    <Button disabled={pending} variant="outline" onClick={() => void handleSync()}>
      <UploadCloud aria-hidden className="mr-1.5 h-4 w-4" />
      {pending ? "Starting…" : "Sync template update"}
    </Button>
  );
}
