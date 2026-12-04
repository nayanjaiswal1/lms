"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { AI_BUDGET_MAX_USD } from "@/lib/platform-ai-usage";
import { setAiBudgetAction } from "./actions";

/** Owner-only: set or clear one org's monthly AI budget (USD). */
export function BudgetForm({ orgId, orgName, budgetUsd }: { orgId: string; orgName: string; budgetUsd: number | null }) {
  const [value, setValue] = useState(budgetUsd === null ? "" : String(budgetUsd));
  const [pending, startTransition] = useTransition();

  const save = (next: number | null) =>
    startTransition(async () => {
      const result = await setAiBudgetAction(orgId, next);
      if (result.error) toast.error(result.error);
      else {
        toast.success(next === null ? "Budget removed." : "Budget saved.");
        if (next === null) setValue("");
      }
    });

  const parsed = value.trim() === "" ? null : Number(value);
  const invalid = parsed !== null && (!Number.isFinite(parsed) || parsed < 0.01 || parsed > AI_BUDGET_MAX_USD);

  return (
    <form
      className="flex items-center justify-end gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (!invalid) save(parsed);
      }}
    >
      <Input
        aria-label={`Monthly budget in USD for ${orgName}`}
        className="w-28"
        inputMode="decimal"
        onChange={(e) => setValue(e.target.value)}
        placeholder="No limit"
        value={value}
      />
      <Button disabled={pending || invalid} size="sm" type="submit">
        {pending ? "Saving…" : "Save"}
      </Button>
    </form>
  );
}
