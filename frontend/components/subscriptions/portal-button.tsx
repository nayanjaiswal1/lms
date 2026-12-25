"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { openBillingPortalAction } from "@/lib/subscriptions/actions";
import type { SubscriptionAccount } from "@/lib/subscriptions/types";

export function PortalButton({ account }: { account: SubscriptionAccount }) {
  const [pending, start] = useTransition();
  const open = () =>
    start(async () => {
      const { data, error } = await openBillingPortalAction(account);
      if (data) window.location.assign(data.url);
      else toast.error(error ?? "Could not open the billing portal.");
    });
  return (
    <Button disabled={pending} onClick={open} size="sm" variant="outline">
      {pending ? "Opening…" : "Payment details and invoices"}
    </Button>
  );
}
