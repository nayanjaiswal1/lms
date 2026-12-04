"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button, buttonVariants } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { ORG_REASON_MAX } from "@/lib/platform-orgs";
import type { ActionResult } from "@/lib/server/api";
import { cn } from "@/lib/utils";

interface ReasonActionButtonProps {
  label: string;
  title: string;
  description: string;
  successMessage: string;
  /** Server action bound to its target; receives the reason (empty when not asked or left blank). */
  action: (reason: string) => Promise<ActionResult>;
  /** Shows a reason box whose text is kept in the audit log. */
  askReason?: boolean;
  destructive?: boolean;
}

/** A platform action that confirms first, optionally records a reason, and reports the outcome in a toast. */
export function ReasonActionButton({
  label,
  title,
  description,
  successMessage,
  action,
  askReason = false,
  destructive = false,
}: ReasonActionButtonProps) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [isPending, startTransition] = useTransition();

  const confirm = () =>
    startTransition(async () => {
      const result = await action(reason);
      if (result.error) toast.error(result.error);
      else {
        toast.success(successMessage);
        setReason("");
      }
      setOpen(false);
    });

  return (
    <>
      <Button onClick={() => setOpen(true)} size="sm" variant={destructive ? "destructive" : "outline"}>
        {label}
      </Button>
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>{title}</AlertDialogTitle>
            <AlertDialogDescription>{description}</AlertDialogDescription>
          </AlertDialogHeader>
          {askReason && (
            <Input
              aria-label="Reason (optional)"
              maxLength={ORG_REASON_MAX}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Reason (optional, kept in the audit log)"
              value={reason}
            />
          )}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancel</AlertDialogCancel>
            <AlertDialogAction
              className={cn(destructive && buttonVariants({ variant: "destructive" }))}
              disabled={isPending}
              onClick={(e) => {
                e.preventDefault();
                confirm();
              }}
            >
              {isPending ? `${label}…` : label}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
