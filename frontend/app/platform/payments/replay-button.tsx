"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { replayEventAction } from "./actions";

interface ReplayButtonProps {
  eventId: string;
  purchaseId?: string;
}

export function ReplayButton({ eventId, purchaseId }: ReplayButtonProps) {
  const [pending, startTransition] = useTransition();
  const replay = () =>
    startTransition(async () => {
      const result = await replayEventAction(eventId, purchaseId);
      if (result.error) toast.error(result.error);
      else if (result.data?.error) toast.error(`Replayed, but it still fails: ${result.data.error}`);
      else toast.success("Event replayed and applied.");
    });
  return (
    <Button disabled={pending} onClick={replay} size="sm" variant="outline">
      {pending ? "Replaying…" : "Replay"}
    </Button>
  );
}
