"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cancelChangeRequestAction } from "@/app/(app)/org/settings/change-requests-actions";

interface CancelChangeRequestButtonProps {
  orgId: string;
  requestId: string;
}

export function CancelChangeRequestButton({ orgId, requestId }: CancelChangeRequestButtonProps) {
  const [isPending, startTransition] = useTransition();

  function cancel() {
    startTransition(async () => {
      const result = await cancelChangeRequestAction(orgId, requestId);
      if (result.ok) toast.success("Request cancelled.");
      else toast.error(result.error ?? "Couldn't cancel this request.");
    });
  }

  return (
    <Button disabled={isPending} size="sm" type="button" variant="ghost" onClick={cancel}>
      {isPending ? "Cancelling…" : "Cancel request"}
    </Button>
  );
}
