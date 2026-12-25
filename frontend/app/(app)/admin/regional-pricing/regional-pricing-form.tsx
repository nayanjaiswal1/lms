"use client";

import { useFieldArray, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Plus, Trash2 } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import type { RegionalPricingSettings } from "@/lib/server/regional-pricing";
import { saveRegionalPricingAction } from "./actions";

const MAX_ALLOWED_DISCOUNT = 90;

const Schema = z
  .object({
    enabled: z.boolean(),
    min_discount_pct: z.coerce.number().int().min(0).max(MAX_ALLOWED_DISCOUNT),
    max_discount_pct: z.coerce.number().int().min(1).max(MAX_ALLOWED_DISCOUNT),
    overrides: z.array(
      z.object({
        code: z.string().trim().toUpperCase().regex(/^[A-Z]{2}$/, "Two-letter country code"),
        factor: z.coerce.number().gt(0, "Above 0").max(1, "At most 1"),
      }),
    ),
  })
  .refine((v) => v.min_discount_pct <= v.max_discount_pct, {
    message: "Minimum must not exceed maximum",
    path: ["min_discount_pct"],
  })
  .refine((v) => new Set(v.overrides.map((o) => o.code)).size === v.overrides.length, {
    message: "Each country can only be overridden once",
    path: ["overrides"],
  });
type FormInput = z.input<typeof Schema>;
type FormData = z.output<typeof Schema>;

interface RegionalPricingFormProps {
  settings: RegionalPricingSettings;
}

export function RegionalPricingForm({ settings }: RegionalPricingFormProps) {
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(Schema),
    defaultValues: {
      enabled: settings.enabled,
      min_discount_pct: settings.min_discount_pct,
      max_discount_pct: settings.max_discount_pct,
      overrides: Object.entries(settings.overrides ?? {}).map(([code, factor]) => ({ code, factor })),
    },
  });
  const overrides = useFieldArray({ control: form.control, name: "overrides" });

  const onSubmit = async (data: FormData) => {
    const res = await saveRegionalPricingAction({
      enabled: data.enabled,
      min_discount_pct: data.min_discount_pct,
      max_discount_pct: data.max_discount_pct,
      overrides: Object.fromEntries(data.overrides.map((o) => [o.code, o.factor])),
    });
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Regional pricing saved.");
  };

  return (
    <Form {...form}>
      <form className="card-base form-stack p-5" onSubmit={form.handleSubmit(onSubmit)}>
        <FormSwitchField
          control={form.control}
          description="Learners see a lower price based on where they are. Discounts never stack with coupons: the larger one applies."
          label="Regional pricing"
          name="enabled"
        />
        <div className="grid-responsive-2">
          <FormInputField
            control={form.control}
            description="Smaller discounts are dropped."
            inputMode="numeric"
            label="Minimum discount (%)"
            name="min_discount_pct"
          />
          <FormInputField
            control={form.control}
            description="Larger discounts are capped here."
            inputMode="numeric"
            label="Maximum discount (%)"
            name="max_discount_pct"
          />
        </div>
        <fieldset className="space-y-3">
          <legend className="text-sm font-medium text-foreground">Country overrides</legend>
          <p className="text-sm text-muted-foreground">
            Replace the built-in price factor for a country. 1 means full price, 0.4 means 40% of the price.
          </p>
          {overrides.fields.map((field, i) => (
            <div className="flex items-start gap-2" key={field.id}>
              <div className="min-w-0 flex-1">
                <FormInputField control={form.control} label="Country code" maxLength={2} name={`overrides.${i}.code`} />
              </div>
              <div className="min-w-0 flex-1">
                <FormInputField control={form.control} inputMode="decimal" label="Price factor" name={`overrides.${i}.factor`} />
              </div>
              <Button
                aria-label="Remove override"
                className="mt-7"
                size="icon"
                type="button"
                variant="ghost"
                onClick={() => overrides.remove(i)}
              >
                <Trash2 aria-hidden className="size-4" />
              </Button>
            </div>
          ))}
          {form.formState.errors.overrides?.root?.message && (
            <p className="text-sm text-destructive">{form.formState.errors.overrides.root.message}</p>
          )}
          <div>
            <Button type="button" variant="outline" onClick={() => overrides.append({ code: "", factor: 1 })}>
              <Plus aria-hidden className="size-4" />
              Add override
            </Button>
          </div>
        </fieldset>
        <div>
          <Button disabled={form.formState.isSubmitting} type="submit">
            {form.formState.isSubmitting ? "Saving…" : "Save"}
          </Button>
        </div>
      </form>
    </Form>
  );
}
