"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { saveBillingProfileAction } from "@/lib/billing/actions";
import type { BillingProfile } from "@/lib/billing/types";

const schema = z.object({
  name: z.string().trim().min(1, "Enter a name").max(200),
  address: z.string().trim().min(1, "Enter an address").max(500),
  country: z.string().trim().regex(/^[A-Za-z]{2}$/, "Use two letters, such as IN"),
  region: z.string().trim().regex(/^[A-Za-z0-9]{0,3}$/, "Use the short code, such as CA"),
  tax_id: z.string().trim().max(40),
});

interface BillingProfileFormProps {
  initial: BillingProfile | null;
  onSaved?: () => void;
}

export function BillingProfileForm({ initial, onSaved }: BillingProfileFormProps) {
  const form = useForm<BillingProfile>({
    resolver: zodResolver(schema),
    defaultValues: initial ?? { name: "", address: "", country: "", region: "", tax_id: "" },
  });
  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveBillingProfileAction(v);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Billing address saved");
    form.reset(result.data ?? v);
    onSaved?.();
  });
  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <FormInputField autoComplete="name" control={form.control} label="Name on the invoice" name="name" />
        <FormTextareaField autoComplete="street-address" control={form.control} label="Address" name="address" rows={2} />
        <div className="grid gap-4 sm:grid-cols-3">
          <FormInputField autoComplete="country" control={form.control} description="Two letters, such as IN or US" label="Country" maxLength={2} name="country" />
          <FormInputField control={form.control} description="Two-letter state code, if your country uses one on invoices" label="State code" maxLength={3} name="region" />
          <FormInputField control={form.control} description="Optional" label="GSTIN or VAT number" name="tax_id" />
        </div>
        <Button className="self-start" disabled={form.formState.isSubmitting} type="submit">{form.formState.isSubmitting ? "Saving…" : "Save address"}</Button>
      </form>
    </Form>
  );
}
