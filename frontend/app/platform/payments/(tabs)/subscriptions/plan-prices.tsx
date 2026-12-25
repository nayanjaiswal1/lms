"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { ReasonActionButton } from "@/components/platform/reason-action-button";
import { addPlanPriceAction, removePlanPriceAction } from "@/lib/subscriptions/actions";
import type { AdminPlan, AdminPlanPrice } from "@/lib/subscriptions/types";

const schema = z.object({
  tier_id: z.string().min(1, "Choose a plan"),
  provider: z.string().min(1, "Choose a gateway"),
  provider_price_ref: z.string().trim().min(1, "Enter the price id").max(200),
});
type FormData = z.infer<typeof schema>;

interface PlanPricesProps {
  gateways: string[];
  plans: AdminPlan[];
  prices: AdminPlanPrice[];
}

export function PlanPrices({ gateways, plans, prices }: PlanPricesProps) {
  const form = useForm<FormData>({
    resolver: zodResolver(schema),
    defaultValues: { tier_id: "", provider: gateways[0] ?? "", provider_price_ref: "" },
  });
  const onSubmit = form.handleSubmit(async (values) => {
    const { error, fieldErrors } = await addPlanPriceAction(values);
    if (error || fieldErrors) {
      for (const [name, message] of Object.entries(fieldErrors ?? {})) form.setError(name as keyof FormData, { message });
      if (!fieldErrors) toast.error(error);
      return;
    }
    form.reset({ ...values, provider_price_ref: "" });
    toast.success("Price added.");
  });
  return (
    <>
      {gateways.length === 0 ? (
        <p className="text-sm text-muted-foreground">No payment gateway is configured on the server.</p>
      ) : (
        <Form {...form}>
          <form noValidate className="grid items-start gap-4 sm:grid-cols-3" onSubmit={onSubmit}>
            <FormSelectField control={form.control} label="Plan" name="tier_id" options={plans.map((p) => ({ value: p.tier_id, label: p.name }))} placeholder="Choose a plan" />
            <FormSelectField control={form.control} label="Gateway" name="provider" options={gateways.map((g) => ({ value: g, label: g }))} placeholder="Choose a gateway" />
            <FormInputField autoComplete="off" control={form.control} description="Stripe price id (price_…) or Razorpay plan id (plan_…)" label="Price id" name="provider_price_ref" />
            <Button className="justify-self-start" disabled={form.formState.isSubmitting} type="submit">
              {form.formState.isSubmitting ? "Checking…" : "Add price"}
            </Button>
          </form>
        </Form>
      )}
      {prices.length === 0 ? (
        <div className="empty-state">
          <p className="text-muted-foreground">No plan prices yet, so no plan can be bought.</p>
        </div>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
                <th className="pb-2 pr-6 font-medium">Plan</th>
                <th className="pb-2 pr-6 font-medium">Price</th>
                <th className="pb-2 pr-6 font-medium">Gateway</th>
                <th className="pb-2 pr-6 font-medium">Price id</th>
                <th className="pb-2 pr-6 text-right font-medium">Subscriptions</th>
                <th className="pb-2 font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              {prices.map((p) => (
                <tr className="border-b border-border last:border-0" key={p.id}>
                  <td className="py-3 pr-6">{p.tier_name}</td>
                  <td className="py-3 pr-6 tabular-nums">{formatMoney(p.amount_cents, p.currency)} a {p.interval}</td>
                  <td className="py-3 pr-6">{p.provider}</td>
                  <td className="break-all py-3 pr-6">{p.provider_price_ref}</td>
                  <td className="py-3 pr-6 text-right tabular-nums">{p.live_subscriptions}</td>
                  <td className="py-3">
                    <ReasonActionButton
                      action={() => removePlanPriceAction(p.id)}
                      description="New customers can no longer buy this price. Current subscriptions keep running."
                      destructive
                      label="Remove"
                      successMessage="Price removed."
                      title={`Stop selling ${p.tier_name} at this price?`}
                    />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </>
  );
}
