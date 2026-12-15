"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { reviewSimilarityFlagAction } from "@/lib/integrity/actions";
import type { FlagStatus } from "@/lib/integrity/types";

interface FlagReviewButtonsProps {
  id: string;
  status: FlagStatus;
}

const DONE: Record<FlagStatus, string> = {
  open: "Flag reopened.",
  confirmed: "Marked as copied.",
  dismissed: "Flag dismissed.",
};

export function FlagReviewButtons({ id, status }: FlagReviewButtonsProps) {
  const [pending, startTransition] = useTransition();
  const review = (next: FlagStatus) =>
    startTransition(async () => {
      const res = await reviewSimilarityFlagAction(id, next);
      if (!res.ok) {
        toast.error(res.error ?? "Couldn't update the flag.");
        return;
      }
      toast.success(DONE[next]);
    });

  if (status !== "open") {
    return (
      <Button disabled={pending} variant="outline" onClick={() => review("open")}>
        Reopen
      </Button>
    );
  }
  return (
    <div className="flex flex-wrap gap-2">
      <Button disabled={pending} onClick={() => review("confirmed")}>
        Confirm copied
      </Button>
      <Button disabled={pending} variant="outline" onClick={() => review("dismissed")}>
        Dismiss
      </Button>
    </div>
  );
}
