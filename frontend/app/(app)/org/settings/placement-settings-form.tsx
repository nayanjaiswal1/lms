"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { savePlacementSettingsAction } from "@/lib/adaptive/actions";
import type { PlacementSettings } from "@/lib/adaptive/types";

const score = z.string().regex(/^\d{1,3}$/, "Use a whole number").refine((v) => Number(v) >= 1 && Number(v) <= 100, "Use 1 to 100");
const schema = z
  .object({
    intermediate: score,
    advanced: score,
    expert: score,
    cooldown_days: z.string().regex(/^\d{1,2}$/, "Use a whole number").refine((v) => Number(v) <= 90, "Use 0 to 90"),
  })
  .refine((v) => Number(v.intermediate) < Number(v.advanced) && Number(v.advanced) < Number(v.expert), {
    message: "Each level needs a higher score than the one before",
    path: ["expert"],
  });
type Values = z.infer<typeof schema>;

export function PlacementSettingsForm({ initial }: { initial: PlacementSettings }) {
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      intermediate: String(initial.intermediate),
      advanced: String(initial.advanced),
      expert: String(initial.expert),
      cooldown_days: String(initial.cooldown_days),
    },
  });
  const { isSubmitting, isDirty } = form.formState;

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await savePlacementSettingsAction({
      intermediate: Number(v.intermediate),
      advanced: Number(v.advanced),
      expert: Number(v.expert),
      cooldown_days: Number(v.cooldown_days),
    });
    if (result.error) {
      toast.error(result.error);
      return;
    }
    form.reset(v);
    toast.success("Placement test settings saved.");
  });

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <div className="grid gap-4 sm:grid-cols-2">
          <FormInputField control={form.control} label="Intermediate from (%)" name="intermediate" />
          <FormInputField control={form.control} label="Advanced from (%)" name="advanced" />
          <FormInputField control={form.control} label="Expert from (%)" name="expert" />
          <FormInputField control={form.control} label="Days before a retake" name="cooldown_days" />
        </div>
        <Button className="w-fit" disabled={isSubmitting || !isDirty} type="submit">{isSubmitting ? "Saving…" : "Save"}</Button>
      </form>
    </Form>
  );
}
