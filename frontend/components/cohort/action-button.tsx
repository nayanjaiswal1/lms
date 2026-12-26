"use client";

import { useState, useTransition, type ComponentProps } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import type { ActionResult } from "@/lib/server/api";

interface ActionButtonProps extends Omit<ComponentProps<typeof Button>, "onClick" | "action"> {
  run: () => Promise<ActionResult<unknown>>;
  success?: string;
  confirm?: { title: string; description: string; label: string };
  successHref?: string;
}

export function ActionButton({ run, success, confirm, successHref, children, disabled, ...props }: ActionButtonProps) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [asking, setAsking] = useState(false);

  const go = () =>
    startTransition(async () => {
      const result = await run();
      if (result.error) {
        toast.error(result.error);
        return;
      }
      if (success) toast.success(success);
      if (successHref) router.push(successHref);
    });

  return (
    <>
      <Button type="button" {...props} disabled={disabled || pending} onClick={confirm ? () => setAsking(true) : go}>
        {children}
      </Button>
      {confirm && (
        <ConfirmDialog
          destructive
          confirmLabel={confirm.label}
          description={confirm.description}
          open={asking}
          pending={pending}
          title={confirm.title}
          onConfirm={go}
          onOpenChange={setAsking}
        />
      )}
    </>
  );
}
