"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Plus, Trash2 } from "lucide-react";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { DialogFooter } from "@/components/ui/dialog";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { DEFAULT_REVISION_INTERVALS, REVISION_MAX_DAYS, REVISION_MAX_STEPS } from "@/lib/constants";
import { updateSheetSettingsAction } from "@/lib/sheets/actions";
import { cumulativeDays } from "@/lib/sheets/revision";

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
  sheetId: string;
  intervals: number[];
  onDone: () => void;
}

const toSteps = (days: readonly number[]) => days.map((d) => ({ days: d }));

/** Edits the sheet's revision schedule: one row per step, in days after the previous milestone. */
export function RevisionScheduleForm({ sheetId, intervals, onDone }: RevisionScheduleFormProps) {
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(Schema),
    defaultValues: { steps: toSteps(intervals) },
  });
  const { fields, append, remove } = useFieldArray({ control: form.control, name: "steps" });
  const steps = useWatch({ control: form.control, name: "steps" });
  const days = steps.map((s) => Number(s.days)).filter((d) => Number.isFinite(d) && d >= 1);
  const landing = cumulativeDays(days);

  async function onSubmit(data: FormData) {
    const result = await updateSheetSettingsAction(sheetId, data.steps.map((s) => s.days));
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't save your revision schedule.");
      return;
    }
    toast.success("Revision schedule saved.");
    onDone();
  }

  return (
    <Form {...form}>
      <form className="space-y-4" onSubmit={form.handleSubmit(onSubmit)}>
        <p className="text-sm text-muted-foreground">
          Each step is the number of days to wait before the next revision: after solving a problem, then after each
          revision you finish. When the last step is done the problem is complete.
        </p>

        <ul className="space-y-2">
          {fields.map((field, i) => (
            <li className="flex items-end gap-2" key={field.id}>
              <div className="flex-1">
                <FormInputField
                  control={form.control}
                  inputMode="numeric"
                  label={`Revision ${i + 1} · days after ${i === 0 ? "solving" : `revision ${i}`}`}
                  max={REVISION_MAX_DAYS}
                  min={1}
                  name={`steps.${i}.days`}
                  type="number"
                />
              </div>
              <Button
                aria-label={`Remove revision ${i + 1}`}
                disabled={fields.length === 1}
                size="icon"
                type="button"
                variant="ghost"
                onClick={() => remove(i)}
              >
                <Trash2 aria-hidden className="h-4 w-4" />
              </Button>
            </li>
          ))}
        </ul>

        <div className="flex flex-wrap gap-2">
          <Button
            disabled={fields.length >= REVISION_MAX_STEPS}
            size="sm"
            type="button"
            variant="outline"
            onClick={() => append({ days: (days.at(-1) ?? 0) + 2 })}
          >
            <Plus aria-hidden className="h-4 w-4" />
            Add a step
          </Button>
          <Button
            size="sm"
            type="button"
            variant="ghost"
            onClick={() => form.setValue("steps", toSteps(DEFAULT_REVISION_INTERVALS), { shouldDirty: true })}
          >
            Use {DEFAULT_REVISION_INTERVALS.join(", ")}
          </Button>
        </div>

        {landing.length > 0 && (
          <div className="rounded-md border border-border bg-muted/30 p-3">
            <p className="mb-2 text-xs font-medium text-muted-foreground">If you revise on time</p>
            <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm tabular-nums text-foreground">
              {landing.map((day, i) => (
                <li key={i}>
                  <span className="text-muted-foreground">Revision {i + 1}:</span> day {day}
                </li>
              ))}
            </ul>
          </div>
        )}

        <p className="text-xs text-muted-foreground">
          Applies to this sheet only. Saving re-dates the next revision of the problems you have already solved here.
        </p>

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
