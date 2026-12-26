"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { Clock } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message";

export function CheckoutNotice() {
  const [pending, start] = useTransition();
  const router = useRouter();
  return (
    <output className="card-base flex flex-col items-start gap-3 p-5 sm:flex-row sm:items-center sm:justify-between">
      <IconMessage icon={Clock} variant="plain">
        We are waiting for the payment gateway to confirm your plan. This usually takes under a minute.
      </IconMessage>
      <Button disabled={pending} onClick={() => start(() => router.refresh())} size="sm" variant="outline">
        {pending ? "Checking…" : "Check again"}
      </Button>
    </output>
  );
}
