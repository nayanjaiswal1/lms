"use client";

import { RefreshCw } from "lucide-react";
import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { reprovisionProjectTeamAction } from "@/lib/workspace/project-actions";

interface ReprovisionTeamButtonProps {
  teamId: string;
}

export function ReprovisionTeamButton({ teamId }: ReprovisionTeamButtonProps) {
  const [pending, start] = useTransition();

  const run = () =>
    start(async () => {
      const res = await reprovisionProjectTeamAction(teamId);
      if (res.error) toast.error(res.error);
      else toast.success("Reprovision queued.");
    });

  return (
    <Button disabled={pending} size="sm" variant="outline" onClick={run}>
      <RefreshCw aria-hidden className="mr-1.5 h-4 w-4" />
      {pending ? "Queuing…" : "Reprovision"}
    </Button>
  );
}
