"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { ActionResult } from "@/lib/server/api";

interface ConfirmActionButtonProps {
  label: string;
  title: string;
  description: string;
  successMessage: string;
  /** A server action already bound to the user (and passkey) it acts on. */
  action: () => Promise<ActionResult>;
  destructive?: boolean;
  size?: "sm" | "default";
}

/** A support action that asks for confirmation first, then reports the outcome in a toast. */
export function ConfirmActionButton({
  label,
  title,
  description,
  successMessage,
  action,
  destructive = false,
  size = "sm",
}: ConfirmActionButtonProps) {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();

  const confirm = () =>
    startTransition(async () => {
      const result = await action();
      if (result.error) toast.error(result.error);
      else toast.success(successMessage);
      setOpen(false);
    });

  return (
    <>
      <Button onClick={() => setOpen(true)} size={size} variant="outline">
        {label}
      </Button>
      <ConfirmDialog
        confirmLabel={label}
        description={description}
        destructive={destructive}
        onConfirm={confirm}
        onOpenChange={setOpen}
        open={open}
        pending={isPending}
        title={title}
      />
    </>
  );
}
