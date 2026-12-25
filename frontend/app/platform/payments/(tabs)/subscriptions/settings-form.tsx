"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { saveSubscriptionSettingsAction } from "@/lib/subscriptions/actions";
import type { SubscriptionSettings } from "@/lib/subscriptions/types";

const schema = z.object({
  enabled: z.boolean(),
  grace_days: z.coerce.number().int("Use whole days").min(0).max(60),
});
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

export function SettingsForm({ settings, hasPrices }: { settings: SubscriptionSettings; hasPrices: boolean }) {
  const form = useForm<FormInput, unknown, FormData>({ resolver: zodResolver(schema), defaultValues: settings });
  const onSubmit = form.handleSubmit(async (values) => {
    const { error } = await saveSubscriptionSettingsAction(values);
    if (error) toast.error(error);
    else {
      form.reset(values);
      toast.success("Saved.");
    }
  });
  return (
    <Form {...form}>
      <form noValidate className="flex max-w-xl flex-col gap-4" onSubmit={onSubmit}>
        <FormSwitchField
          control={form.control}
          description={hasPrices ? "Plans with a price below can be bought." : "Nothing is sold until you also add a plan price below."}
          label="Sell subscriptions"
          name="enabled"
        />
        <FormInputField
          control={form.control}
          description="Days a customer keeps access after a failed payment."
          inputMode="numeric"
          label="Grace period (days)"
          name="grace_days"
          type="number"
        />
        <Button className="self-start" disabled={form.formState.isSubmitting || !form.formState.isDirty} type="submit">
          {form.formState.isSubmitting ? "Saving…" : "Save"}
        </Button>
      </form>
    </Form>
  );
}
