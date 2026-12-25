"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { addTaxRateAction, loadMoreTaxRatesAction, setTaxRateActiveAction } from "@/lib/billing/actions";
import { percent, type TaxRate } from "@/lib/billing/types";
import { useInfinitePage } from "@/lib/use-infinite-page";

const schema = z.object({
  country: z.string().trim().regex(/^[A-Za-z]{2}$/, "Two letters"),
  region: z.string().trim().regex(/^[A-Za-z0-9]{0,3}$/, "Short code"),
  name: z.string().trim().min(1, "Name the tax").max(40),
  rate: z.coerce.number().min(0).max(100),
});
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

function RateRow({ rate }: { rate: TaxRate }) {
  const [pending, start] = useTransition();
  const place = rate.region ? `${rate.country}, ${rate.region}` : rate.country;
  return (
    <li className="flex-between gap-4 py-3">
      <span>{place} · {rate.name} · {percent(rate.rate_bp)}</span>
      <Switch
        aria-label={`Charge ${rate.name} in ${place}`}
        checked={rate.active}
        disabled={pending}
        onCheckedChange={(active) =>
          start(async () => {
            const { error } = await setTaxRateActiveAction(rate.id, active);
            if (error) toast.error(error);
          })
        }
      />
    </li>
  );
}

export function TaxRates({ page }: { page: Page<TaxRate> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreTaxRatesAction);
  const form = useForm<FormInput, unknown, FormData>({ resolver: zodResolver(schema), defaultValues: { country: "", region: "", name: "", rate: "" } });
  const onSubmit = form.handleSubmit(async ({ rate, ...v }) => {
    const { error } = await addTaxRateAction({ ...v, rate_bp: Math.round(rate * 100) });
    if (error) toast.error(error);
    else form.reset();
  });
  return (
    <>
      <Form {...form}>
        <form noValidate className="grid items-end gap-4 sm:grid-cols-5" onSubmit={onSubmit}>
          <FormInputField control={form.control} label="Country" maxLength={2} name="country" />
          <FormInputField control={form.control} label="State code" maxLength={3} name="region" />
          <FormInputField control={form.control} label="Name" name="name" />
          <FormInputField control={form.control} label="Rate (%)" name="rate" step="any" type="number" />
          <Button disabled={form.formState.isSubmitting} type="submit">Add and turn on</Button>
        </form>
      </Form>
      <ul className="flex flex-col divide-y divide-border">{items.map((r) => <RateRow key={r.id} rate={r} />)}</ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
