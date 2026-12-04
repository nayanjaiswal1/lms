"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { useIdempotencyKey } from "@nayanjaiswal1/kit/hooks/use-idempotency-key";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { TagInput } from "@nayanjaiswal1/kit/ui/tag-input";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { ROADMAP_LIMITS, SKILL_LEVEL_OPTIONS } from "@/lib/constants";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { generatePathAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";
import type { GenerateProfileDefaults } from "@/lib/server/paths";

const { GOAL_MAX, ROLE_MAX, FOCUS_AREAS_MAX, FOCUS_AREA_MAX, WEEKS_MAX } = ROADMAP_LIMITS;

const GenerateSchema = z.object({
  goal_description: z.string().min(1, "Describe your goal.").max(GOAL_MAX, `Keep it under ${GOAL_MAX} characters.`),
  target_role: z.string().max(ROLE_MAX, `Keep it under ${ROLE_MAX} characters.`).optional(),
  skill_level: z.string().optional(),
  timeframe_weeks: z
    .string()
    .refine((v) => v === "" || (/^\d+$/.test(v) && Number(v) >= 1 && Number(v) <= WEEKS_MAX), `Enter 1 to ${WEEKS_MAX} weeks.`)
    .optional(),
  focus_areas: z
    .array(z.string().max(FOCUS_AREA_MAX, `Each focus area is at most ${FOCUS_AREA_MAX} characters.`))
    .max(FOCUS_AREAS_MAX, `Add at most ${FOCUS_AREAS_MAX} focus areas.`),
});

type GenerateFormData = z.infer<typeof GenerateSchema>;

interface NewGeneratedPathFormProps {
  defaults: GenerateProfileDefaults | null;
}

export function NewGeneratedPathForm({ defaults }: NewGeneratedPathFormProps) {
  const router = useRouter();
  const focus = useFocusCheck();
  const withKey = useIdempotencyKey();
  const [serverError, setServerError] = useState<string | undefined>();

  const form = useForm<GenerateFormData>({
    resolver: zodResolver(GenerateSchema),
    defaultValues: {
      goal_description: defaults?.career_goal ?? defaults?.learning_goal ?? "",
      target_role: "",
      skill_level: defaults?.skill_level ?? "",
      timeframe_weeks: "",
      focus_areas: [],
    },
  });

  async function onSubmit(data: GenerateFormData) {
    setServerError(undefined);
    if (!(await focus.confirm("a new path", "Generate"))) return;
    const weeks = data.timeframe_weeks ? parseInt(data.timeframe_weeks, 10) : undefined;
    const input = {
      goal_description: data.goal_description,
      target_role: data.target_role || undefined,
      skill_level: data.skill_level || undefined,
      timeframe_weeks: weeks && !isNaN(weeks) ? weeks : undefined,
      focus_areas: data.focus_areas.length > 0 ? data.focus_areas : undefined,
    };
    const result = await withKey((key) => generatePathAction(input, key));
    if (!result.ok || !result.data) {
      const fields = Object.entries(result.fieldErrors ?? {}).filter(([name]) => name in GenerateSchema.shape);
      for (const [name, message] of fields) form.setError(name as keyof GenerateFormData, { message });
      if (fields.length > 0) form.setFocus(fields[0][0] as keyof GenerateFormData);
      setServerError(fields.length > 0 ? undefined : (result.error ?? "Something went wrong."));
      return;
    }
    router.push(ROUTES.learningPath(result.data.slug));
  }

  const pending = form.formState.isSubmitting;

  return (
    <>
    <FocusCheckDialog {...focus.dialog} />
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
        <FormField
          control={form.control}
          name="goal_description"
          render={({ field }) => (
            <FormItem>
              <FormLabel>What do you want to achieve?</FormLabel>
              <FormControl>
                <Textarea
                  className="resize-none text-sm"
                  disabled={pending}
                  placeholder="e.g. Become a job-ready backend engineer in 12 weeks — Go, PostgreSQL, and enough DSA to pass interviews."
                  rows={5}
                  {...field}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormInputField
          control={form.control}
          disabled={pending}
          label="Target role (optional)"
          name="target_role"
          placeholder="e.g. Backend Engineer"
        />

        <div className="stack-sm">
          <FormSelectField
            control={form.control}
            disabled={pending}
            label="Current skill level"
            name="skill_level"
            options={SKILL_LEVEL_OPTIONS}
            placeholder="Select a level"
          />
          <FormInputField
            control={form.control}
            disabled={pending}
            label="Timeframe (weeks, optional)"
            max={WEEKS_MAX}
            min={1}
            name="timeframe_weeks"
            placeholder="e.g. 12"
            type="number"
          />
        </div>

        <FormField
          control={form.control}
          name="focus_areas"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Focus areas (optional)</FormLabel>
              <FormControl>
                <TagInput
                  disabled={pending}
                  placeholder="e.g. Go, PostgreSQL: press Enter to add"
                  value={field.value}
                  onChange={field.onChange}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        {serverError && (
          <p className="rounded-md bg-destructive/10 p-3 text-sm text-destructive" role="alert">{serverError}</p>
        )}

        <Button className="w-full sm:w-auto" disabled={pending} type="submit">
          {pending ? "Starting generation…" : "Generate my path"}
        </Button>
      </form>
    </Form>
    </>
  );
}
