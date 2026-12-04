"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { endViewAsAction } from "@/app/actions/view-as-actions";
import { Button } from "@nayanjaiswal1/kit/ui/button";

export function ViewAsExitButton({ userId }: { userId: string }) {
  const [isPending, startTransition] = useTransition();
  return (
    <Button
      disabled={isPending}
      onClick={() =>
        startTransition(async () => {
          const result = await endViewAsAction(userId);
          if (result?.error) toast.error(result.error);
        })
      }
      size="sm"
      variant="secondary"
    >
      Exit view
    </Button>
  );
}
