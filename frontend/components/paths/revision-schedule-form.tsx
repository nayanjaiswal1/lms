"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Check, Plus, X } from "lucide-react";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DialogFooter } from "@/components/ui/dialog";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { REVISION_MAX_DAYS, REVISION_MAX_STEPS, REVISION_PRESETS } from "@/lib/constants";
import { cn } from "@/lib/utils";
import styles from "@/components/paths/revision-schedule-form.module.css";
import { updatePathSettingsAction } from "@/lib/paths/actions";
import { cumulativeDays } from "@/lib/paths/revision";

const Schema = z.object({
  steps: z
    .array(
      z.object({
        days: z.coerce
          .number({ error: "Enter a number of days" })
          .int("Whole days only")
          .min(1, "At least 1 day")
          .max(REVISION_MAX_DAYS, `At most ${REVISION_MAX_DAYS} days`),
      }),
    )
    .min(1, "Keep at least one step")
    .max(REVISION_MAX_STEPS, `At most ${REVISION_MAX_STEPS} steps`),
});
type FormInput = z.input<typeof Schema>;
type FormData = z.output<typeof Schema>;

interface RevisionScheduleFormProps {
  pathId: string;
  intervals: number[];
  onDone: () => void;
}

const toSteps = (days: readonly number[]) => days.map((d) => ({ days: d }));

/** Edits the path's revision schedule: a horizontal timeline with one numbered step per revision (the day it lands on, then its days), plus presets and Add a step. */
export function RevisionScheduleForm({ pathId, intervals, onDone }: RevisionScheduleFormProps) {
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(Schema),
    defaultValues: { steps: toSteps(intervals) },
  });
  const { fields, append, remove } = useFieldArray({ control: form.control, name: "steps" });
  const steps = useWatch({ control: form.control, name: "steps" });
  const days = steps.map((s) => Number(s.days)).filter((d) => Number.isFinite(d) && d >= 1);
  const landing = cumulativeDays(days);

  async function onSubmit(data: FormData) {
    const result = await updatePathSettingsAction(pathId, data.steps.map((s) => s.days));
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't save your revision schedule.");
      return;
    }
    toast.success("Revision schedule saved.");
    onDone();
  }

  return (
    <Form {...form}>
      <form className="flex flex-col gap-4" onSubmit={form.handleSubmit(onSubmit)}>
        <fieldset className="flex min-w-0 flex-wrap items-baseline gap-x-6 gap-y-1" aria-label="Presets">
          {REVISION_PRESETS.map((preset) => {
            const active = preset.days.length === days.length && preset.days.every((d, i) => d === days[i]);
            return (
              <Button
                aria-pressed={active}
                className={cn(
                  "h-auto p-0 text-left text-sm font-normal transition-colors hover:text-foreground",
                  active ? "font-medium text-foreground underline decoration-2 underline-offset-4" : "text-muted-foreground",
                )}
                key={preset.label}
                type="button"
                variant="unstyled"
                onClick={() => form.setValue("steps", toSteps(preset.days), { shouldDirty: true })}
              >
                {preset.label} <span className="ml-1 text-xs font-normal tabular-nums text-muted-foreground">{preset.days.join(" · ")}</span>
              </Button>
            );
          })}
        </fieldset>

        <div>
          {/* one frame: every step is a cell with its number and landing day on top and its days stepper below */}
          <ol className="flex overflow-x-auto">
            {fields.map((field, i) => (
              <li className={cn("group relative flex min-w-24 flex-1 flex-col border-y border-l border-input", i === 0 && "rounded-l-md")} key={field.id}>
                <span
                  className={cn(
                    "flex h-8 items-center justify-center gap-1.5 border-b border-input bg-muted/40 text-xs transition-colors group-focus-within:bg-primary group-focus-within:text-primary-foreground",
                    i === 0 && "rounded-tl-md",
                  )}
                >
                  <span className="font-semibold">{i + 1}</span>
                  <span className="tabular-nums opacity-70">{landing[i] ? `Day ${landing[i]}` : ""}</span>
                </span>
                <FormInputField
                  className={cn(styles.stepper, "h-12 rounded-none border-0 bg-transparent pl-3 pr-0 text-base font-medium tabular-nums shadow-none focus-visible:relative focus-visible:z-raised")}
                  control={form.control}
                  hideLabel
                  inputMode="numeric"
                  label={`Number ${i + 1}: ${i === 0 ? "days after solving" : "days after previous"}`}
                  max={REVISION_MAX_DAYS}
                  min={1}
                  name={`steps.${i}.days`}
                  type="number"
                />
                {fields.length > 1 && (
                  <Button
                    aria-label={`Remove number ${i + 1}`}
                    className="absolute right-1 top-1.5 z-raised h-5 w-5 rounded-full opacity-40 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100"
                    size="icon"
                    type="button"
                    variant="ghost"
                    onClick={() => remove(i)}
                  >
                    <X aria-hidden className="h-3 w-3" />
                  </Button>
                )}
              </li>
            ))}
            <li className="flex min-w-24 flex-1 flex-col rounded-r-md border border-input">
              <span className="flex h-8 items-center justify-center gap-1.5 rounded-tr-md border-b border-primary bg-primary text-xs text-primary-foreground">
                <Check aria-hidden className="h-3.5 w-3.5" />
                <span className="tabular-nums">{landing.length > 0 ? `Day ${landing[landing.length - 1]}` : ""}</span>
              </span>
              <Button
                aria-label="Add a step"
                className="h-12 w-full rounded-none rounded-br-md"
                disabled={fields.length >= REVISION_MAX_STEPS}
                size="icon"
                type="button"
                variant="ghost"
                onClick={() => append({ days: (days.at(-1) ?? 0) + 2 })}
              >
                <Plus aria-hidden className="h-5 w-5" />
              </Button>
            </li>
          </ol>
        </div>

        <div className="flex flex-col gap-1 text-xs text-muted-foreground">
          <p>Days to wait after solving, then after each revision. Use the arrows to adjust a step, hover to remove it; + adds one.</p>
          <p>Applies to this path only. Saving re-dates the next revision of the problems you have already solved here.</p>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={onDone}>
            Cancel
          </Button>
          <Button disabled={form.formState.isSubmitting} type="submit">
            Save
          </Button>
        </DialogFooter>
      </form>
    </Form>
  );
}
