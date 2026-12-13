"use client";

import type { ReactNode } from "react";
import type { Control, FieldPath, FieldValues } from "react-hook-form";

import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";

interface LabeledCheckboxFieldProps<TValues extends FieldValues> {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  label: ReactNode;
  disabled?: boolean;
  serverError?: string;
}

export function LabeledCheckboxField<TValues extends FieldValues>({
  control,
  name,
  label,
  disabled,
  serverError,
}: LabeledCheckboxFieldProps<TValues>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <FormItem>
          <div className="flex items-start gap-2.5">
            <FormControl>
              <Checkbox checked={field.value} className="mt-0.5" disabled={disabled} onCheckedChange={field.onChange} />
            </FormControl>
            <FormLabel className="text-sm font-normal leading-relaxed text-muted-foreground">{label}</FormLabel>
          </div>
          <FormMessage>{serverError}</FormMessage>
        </FormItem>
      )}
    />
  );
}
