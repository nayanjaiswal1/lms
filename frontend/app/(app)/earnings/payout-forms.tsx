"use client";

import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { requestPayoutAction, savePayoutMethodAction } from "@/lib/billing/actions";
import type { EarningSource } from "@/lib/billing/types";

export function RequestPayoutButton({ source }: { source: EarningSource }) {
  const [pending, start] = useTransition();
  return (
    <Button
      disabled={pending}
      onClick={() =>
        start(async () => {
          const { error } = await requestPayoutAction(source);
          if (error) toast.error(error);
          else toast.success("Payout requested");
        })
      }
    >
      Request payout
    </Button>
  );
}

export function PayoutMethodForm({ saved }: { saved: boolean }) {
  const [pending, start] = useTransition();
  const submit = (data: FormData) =>
    start(async () => {
      const { error } = await savePayoutMethodAction(formString(data, "details"));
      if (error) toast.error(error);
      else toast.success("Saved");
    });
  return (
    <form action={submit} className="form-stack">
      <h3 className="subsection-title">Where to send the money</h3>
      <Label htmlFor="payout-details">Bank account or UPI ID</Label>
      <Textarea
        required
        aria-describedby="payout-help"
        autoComplete="off"
        id="payout-details"
        maxLength={500}
        name="details"
        placeholder={saved ? "Saved. Type here to replace it." : undefined}
        rows={3}
      />
      <p className="text-sm text-muted-foreground" id="payout-help">Stored encrypted. Only the people who pay you can see it.</p>
      <Button className="self-start" disabled={pending} type="submit" variant="outline">{saved ? "Replace" : "Save"}</Button>
    </form>
  );
}
