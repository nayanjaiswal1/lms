"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { toMajorUnits, toMinorUnits } from "@nayanjaiswal1/kit/lib/money";
import { saveRevenueSettingsAction } from "@/lib/billing/actions";
import type { RevenueSettings } from "@/lib/billing/types";

const days = z.coerce.number().int().min(0).max(365);
const schema = z
  .object({
    seller_name: z.string().trim().max(200),
    seller_address: z.string().trim().max(500),
    seller_tax_id: z.string().trim().max(40),
    share_enabled: z.boolean(),
    share: z.coerce.number().min(0).max(100),
    hold_days: days,
    min_payout: z.coerce.number().positive().max(1_000_000),
    referrals_enabled: z.boolean(),
    commission_type: z.enum(["percentage", "fixed"]),
    commission: z.coerce.number().min(0).max(1_000_000),
    cookie_days: z.coerce.number().int().min(1).max(365),
    referral_hold_days: days,
  })
  .refine((v) => v.commission_type === "fixed" || v.commission <= 100, { path: ["commission"], message: "Use up to 100%" });
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

const COMMISSION_TYPES = [
  { value: "percentage", label: "Percent of the sale" },
  { value: "fixed", label: "Fixed amount" },
];

interface RevenueSettingsFormProps {
  initial: RevenueSettings;
  currency: string;
}

export function RevenueSettingsForm({ initial: s, currency }: RevenueSettingsFormProps) {
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(schema),
    defaultValues: {
      seller_name: s.seller.name,
      seller_address: s.seller.address,
      seller_tax_id: s.seller.tax_id,
      share_enabled: s.share_enabled,
      share: s.share_bp / 100,
      hold_days: s.hold_days,
      min_payout: toMajorUnits(s.min_payout_cents, currency),
      referrals_enabled: s.referrals_enabled,
      commission_type: s.commission_type,
      commission: s.commission_type === "fixed" ? toMajorUnits(s.commission_value, currency) : s.commission_value / 100,
      cookie_days: s.cookie_days,
      referral_hold_days: s.referral_hold_days,
    },
  });
  const share = useWatch({ control: form.control, name: "share_enabled" });
  const referrals = useWatch({ control: form.control, name: "referrals_enabled" });
  const busy = form.formState.isSubmitting;

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveRevenueSettingsAction({
      seller: { name: v.seller_name, address: v.seller_address, tax_id: v.seller_tax_id },
      share_enabled: v.share_enabled,
      share_bp: Math.round(v.share * 100),
      hold_days: v.hold_days,
      min_payout_cents: toMinorUnits(v.min_payout, currency),
      referrals_enabled: v.referrals_enabled,
      commission_type: v.commission_type,
      commission_value: v.commission_type === "fixed" ? toMinorUnits(v.commission, currency) : Math.round(v.commission * 100),
      cookie_days: v.cookie_days,
      referral_hold_days: v.referral_hold_days,
    });
    if (result.error) toast.error(result.error);
    else toast.success("Revenue settings saved");
  });

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <FormInputField control={form.control} description="Printed on new invoices. Your organization name is used when this is empty." label="Legal name" name="seller_name" />
        <FormTextareaField control={form.control} label="Address" name="seller_address" rows={2} />
        <FormInputField control={form.control} label="GSTIN or VAT number" name="seller_tax_id" />
        <FormInputField control={form.control} label={`Smallest payout (${currency})`} name="min_payout" step="any" type="number" />
        <FormSwitchField control={form.control} description="Applies to sales from now on. Set a different split in each course's settings." label="Share course sales with instructors" name="share_enabled" />
        {share && (
          <div className="grid gap-4 sm:grid-cols-2">
            <FormInputField control={form.control} label="Instructor share (%)" name="share" step="any" type="number" />
            <FormInputField control={form.control} label="Days on hold before a payout" name="hold_days" type="number" />
          </div>
        )}
        <FormSwitchField control={form.control} description="Learners get a link and earn when someone buys through it." label="Referral program" name="referrals_enabled" />
        {referrals && (
          <div className="grid gap-4 sm:grid-cols-2">
            <FormSelectField control={form.control} label="Reward" name="commission_type" options={COMMISSION_TYPES} />
            <FormInputField control={form.control} label="Reward value" name="commission" step="any" type="number" />
            <FormInputField control={form.control} label="Days a link counts" name="cookie_days" type="number" />
            <FormInputField control={form.control} label="Days on hold" name="referral_hold_days" type="number" />
          </div>
        )}
        <Button className="self-start" disabled={busy} type="submit">{busy ? "Saving…" : "Save"}</Button>
      </form>
    </Form>
  );
}
