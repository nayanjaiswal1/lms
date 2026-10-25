"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { subscribePathAction } from "@/lib/paths/actions";

export function TrackPathButton({ pathId, name }: { pathId: string; name: string }) {
  const [isPending, startTransition] = useTransition();

  function subscribe() {
    startTransition(async () => {
      const result = await subscribePathAction(pathId);
      if (!result.ok) toast.error(result.error ?? "Couldn't track this path.");
      else toast.success(`Tracking ${name}.`);
    });
  }

  return (
    <Button disabled={isPending} size="sm" onClick={subscribe}>
      {isPending ? "Adding…" : "Track"}
    </Button>
  );
}
