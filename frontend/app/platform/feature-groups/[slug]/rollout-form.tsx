"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { setGroupRolloutAction } from "../actions";

const rolloutSchema = z.object({
  rollout_pct: z.coerce.number().int("Use a whole number.").min(0, "0 to 100.").max(100, "0 to 100."),
});
type RolloutInput = z.input<typeof rolloutSchema>;
type RolloutOutput = z.output<typeof rolloutSchema>;

interface RolloutFormProps {
  slug: string;
  featureKey: string;
  featureLabel: string;
  rolloutPct: number;
}

export function RolloutForm({ slug, featureKey, featureLabel, rolloutPct }: RolloutFormProps) {
  const [isPending, startTransition] = useTransition();
  const form = useForm<RolloutInput, unknown, RolloutOutput>({
    resolver: zodResolver(rolloutSchema),
    values: { rollout_pct: rolloutPct },
  });

  function onSubmit({ rollout_pct }: RolloutOutput) {
    startTransition(async () => {
      const result = await setGroupRolloutAction(slug, featureKey, rollout_pct);
      if (result.ok) toast.success(`${featureLabel}: ${rollout_pct}% of everyone else now gets it.`);
      else toast.error(result.error ?? "Couldn't update the rollout.");
    });
  }

  return (
    <Form {...form}>
      <form noValidate className="flex items-end gap-2" onSubmit={form.handleSubmit(onSubmit)}>
        <FormInputField
          className="w-full sm:w-24"
          control={form.control}
          description="Share of non-members"
          disabled={isPending}
          inputMode="numeric"
          label="Rollout %"
          max={100}
          min={0}
          name="rollout_pct"
          type="number"
        />
        <Button disabled={isPending || !form.formState.isDirty} size="sm" type="submit" variant="outline">
          Save
        </Button>
      </form>
    </Form>
  );
}
