"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { saveGradingAction } from "@/lib/cohort/actions";
import type { Grading } from "@/lib/cohort/types";

const percent = z.coerce.number().int().min(0).max(100);
const schema = z
  .object({
    assignments: percent,
    quizzes: percent,
    attendance: percent,
    projects: percent,
    pass_mark: percent,
    late_after_minutes: z.coerce.number().int().min(0).max(120),
    min_attended_percent: z.coerce.number().int().min(1).max(100),
  })
  .refine((v) => v.assignments + v.quizzes + v.attendance + v.projects === 100, { message: "The four weights must add up to 100", path: ["projects"] });

interface GradingFormProps {
  groupId: string;
  grading: Grading;
}

const FIELDS: { name: keyof Grading; label: string }[] = [
  { name: "assignments", label: "Assignments (%)" },
  { name: "quizzes", label: "Tests (%)" },
  { name: "attendance", label: "Attendance (%)" },
  { name: "projects", label: "Projects (%)" },
  { name: "pass_mark", label: "Pass mark (%)" },
  { name: "late_after_minutes", label: "Late after (minutes)" },
  { name: "min_attended_percent", label: "Full attendance from (%)" },
];

export function GradingForm({ groupId, grading }: GradingFormProps) {
  const form = useForm<z.input<typeof schema>, unknown, z.output<typeof schema>>({ resolver: zodResolver(schema), defaultValues: grading });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveGradingAction(groupId, v);
    if (result.error) toast.error(result.error);
    else toast.success("Grading saved.");
  });

  return (
    <details className="card-base p-4">
      <summary className="cursor-pointer font-medium">Change how grades are calculated</summary>
      <Form {...form}>
        <form noValidate className="form-stack mt-4" onSubmit={onSubmit}>
          <div className="grid gap-4 sm:grid-cols-4">
            {FIELDS.map((f) => <FormInputField control={form.control} key={f.name} label={f.label} name={f.name} type="number" />)}
          </div>
          <Button className="w-fit" disabled={form.formState.isSubmitting} type="submit">Save</Button>
        </form>
      </Form>
    </details>
  );
}
