"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { recordPaymentAction } from "@/lib/tutor/actions";

interface UndoPaymentButtonProps {
  studentId: string;
  credits: number;
  amountCents: number;
  amountText: string;
}

export function UndoPaymentButton({ studentId, credits, amountCents, amountText }: UndoPaymentButtonProps) {
  const [open, setOpen] = useState(false);
  const [pending, startTransition] = useTransition();
  return (
    <>
      <Button size="sm" variant="ghost" onClick={() => setOpen(true)}>Take back</Button>
      <ConfirmDialog
        confirmLabel="Take back"
        description={`This adds a second line for minus ${amountText} and removes ${credits} paid ${credits === 1 ? "class" : "classes"}. Use it for a mistake or money you returned.`}
        open={open}
        pending={pending}
        title="Take back this payment?"
        onConfirm={() =>
          startTransition(async () => {
            const result = await recordPaymentAction({ user_id: studentId, credits: -credits, amount_cents: -amountCents, note: "Payment taken back" });
            if (result.error) toast.error(result.error);
            else toast.success("Payment taken back.");
            setOpen(false);
          })
        }
        onOpenChange={setOpen}
      />
    </>
  );
}
