"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { subscribePathAction } from "@/lib/paths/actions";

export function TrackPathButton({ pathId, name }: { pathId: string; name: string }) {
  const [isPending, startTransition] = useTransition();
  const focus = useFocusCheck();

  function subscribe() {
    startTransition(async () => {
      if (!(await focus.confirm(name, "Track"))) return;
      const result = await subscribePathAction(pathId);
      if (!result.ok) toast.error(result.error ?? "Couldn't track this path.");
      else toast.success(`Tracking ${name}.`);
    });
  }

  return (
    <>
      <Button disabled={isPending} size="sm" onClick={subscribe}>
        {isPending ? "Adding…" : "Track"}
      </Button>
      <FocusCheckDialog {...focus.dialog} />
    </>
  );
}
