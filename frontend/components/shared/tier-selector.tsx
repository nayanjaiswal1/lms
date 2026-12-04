"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import type { ActionResult } from "@/lib/server/api";
import type { PricingTier } from "@/lib/server/pricing";

interface TierSelectorProps {
  currentTierId?: string;
  tiers: PricingTier[];
  onSelect: (tierId: string) => Promise<ActionResult<unknown>>;
  successMessage?: string;
  placeholder?: string;
  ariaLabel?: string;
  disabled?: boolean;
}

export function TierSelector({
  currentTierId = "",
  tiers,
  onSelect,
  successMessage = "Plan tier updated.",
  placeholder,
  ariaLabel,
  disabled,
}: TierSelectorProps) {
  const [isPending, startTransition] = useTransition();

  return (
    <Select
      disabled={isPending || disabled}
      value={currentTierId}
      onValueChange={(tierId) => {
        startTransition(async () => {
          const res = await onSelect(tierId);
          if (res.error) {
            toast.error(res.error);
            return;
          }
          toast.success(successMessage);
        });
      }}
    >
      <SelectTrigger aria-label={ariaLabel} className="w-full sm:w-[220px]">
        <SelectValue placeholder={placeholder} />
      </SelectTrigger>
      <SelectContent>
        {tiers.map((tier) => (
          <SelectItem key={tier.id} value={tier.id}>
            {tier.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
