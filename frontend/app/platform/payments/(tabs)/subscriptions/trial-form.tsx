"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { saveTrialDaysAction } from "@/lib/subscriptions/actions";
import type { AdminPlan } from "@/lib/subscriptions/types";

const schema = z.object({ days: z.coerce.number().int("Use whole days").min(0).max(90) });
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

export function TrialForm({ plan }: { plan: AdminPlan }) {
  const form = useForm<FormInput, unknown, FormData>({ resolver: zodResolver(schema), defaultValues: { days: plan.trial_days } });
  const onSubmit = form.handleSubmit(async ({ days }) => {
    const { error } = await saveTrialDaysAction(plan.tier_id, days);
    if (error) toast.error(error);
    else {
      form.reset({ days });
      toast.success(`${plan.name} trial saved.`);
    }
  });
  return (
    <li>
      <Form {...form}>
        <form noValidate className="flex items-end gap-3" onSubmit={onSubmit}>
          <div className="min-w-0 flex-1">
            <FormInputField control={form.control} inputMode="numeric" label={`${plan.name} (${plan.audience === "org" ? "organization" : "individual"})`} name="days" type="number" />
          </div>
          <Button disabled={form.formState.isSubmitting || !form.formState.isDirty} type="submit" variant="outline">Save</Button>
        </form>
      </Form>
    </li>
  );
}
