"use client";

import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { saveAdmissionFormAction } from "@/lib/cohort/actions";
import type { AdmissionForm } from "@/lib/cohort/types";
import { toLocalInput } from "@/lib/local-datetime";

const lines = (v: string) => v.split("\n").map((l) => l.trim()).filter(Boolean);

const question = z
  .object({
    id: z.string(),
    prompt: z.string().trim().min(1, "Write the question").max(2000),
    type: z.enum(["mcq", "text"]),
    options: z.string(),
    correct: z.string().trim(),
    required: z.boolean(),
    points: z.coerce.number().int().min(1).max(100),
  })
  .refine((q) => q.type !== "mcq" || (lines(q.options).length >= 2 && lines(q.options).length <= 10), { message: "Add 2 to 10 options, one per line", path: ["options"] })
  .refine((q) => q.type !== "mcq" || lines(q.options).includes(q.correct), { message: "Copy one of the options", path: ["correct"] });

const schema = z.object({
  is_open: z.boolean(),
  closes_at: z.string(),
  intro: z.string().max(5000),
  pass_threshold: z.string().refine((v) => v === "" || (/^\d+$/.test(v) && Number(v) <= 100), "Use 0 to 100, or leave it empty"),
  questions: z.array(question).max(50),
});

const TYPES = [
  { value: "text", label: "Written answer" },
  { value: "mcq", label: "Multiple choice" },
];

interface AdmissionFormEditorProps {
  groupId: string;
  form: AdmissionForm;
}

export function AdmissionFormEditor({ groupId, form: saved }: AdmissionFormEditorProps) {
  const form = useForm<z.input<typeof schema>, unknown, z.output<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      is_open: saved.is_open,
      closes_at: saved.closes_at ? toLocalInput(saved.closes_at) : "",
      intro: saved.intro,
      pass_threshold: saved.pass_threshold?.toString() ?? "",
      questions: saved.questions.map((q) => ({ ...q, options: (q.options ?? []).join("\n"), correct: q.correct ?? "" })),
    },
  });
  const questions = useFieldArray({ control: form.control, name: "questions", keyName: "key" });
  const watched = useWatch({ control: form.control, name: "questions" });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveAdmissionFormAction(groupId, {
      is_open: v.is_open,
      closes_at: v.closes_at ? new Date(v.closes_at).toISOString() : null,
      intro: v.intro,
      pass_threshold: v.pass_threshold === "" ? null : Number(v.pass_threshold),
      questions: v.questions.map((q) => ({ ...q, options: q.type === "mcq" ? lines(q.options) : [], correct: q.type === "mcq" ? q.correct : "" })),
    });
    if (result.error) toast.error(result.error);
    else toast.success("Application form saved.");
  });

  return (
    <details className="card-base p-4">
      <summary className="cursor-pointer font-medium">Application form ({saved.is_open ? "open" : "closed"})</summary>
      <Form {...form}>
        <form noValidate className="form-stack mt-4" onSubmit={onSubmit}>
          <FormSwitchField control={form.control} description="Members of your organization can apply to join this group." label="Take applications" name="is_open" />
          <div className="grid gap-4 sm:grid-cols-2">
            <FormInputField control={form.control} label="Closes (optional)" name="closes_at" type="datetime-local" />
            <FormInputField control={form.control} description="Suggests a decision. You always decide yourself." label="Score to suggest accepting (%, optional)" name="pass_threshold" />
          </div>
          <FormTextareaField control={form.control} label="Introduction" name="intro" rows={3} />
          {questions.fields.map((f, i) => (
            <fieldset className="form-stack rounded-lg border border-border p-4" key={f.key}>
              <legend className="px-1 text-sm font-medium">Question {i + 1}</legend>
              <FormTextareaField control={form.control} label="Question" name={`questions.${i}.prompt`} rows={2} />
              <div className="grid gap-4 sm:grid-cols-2">
                <FormSelectField control={form.control} label="Type" name={`questions.${i}.type`} options={TYPES} />
                <FormInputField control={form.control} label="Points" name={`questions.${i}.points`} type="number" />
              </div>
              {watched[i]?.type === "mcq" && (
                <>
                  <FormTextareaField control={form.control} label="Options, one per line" name={`questions.${i}.options`} rows={4} />
                  <FormInputField control={form.control} label="Correct option" name={`questions.${i}.correct`} />
                </>
              )}
              <FormSwitchField control={form.control} label="Required" name={`questions.${i}.required`} />
              <Button className="w-fit" size="sm" type="button" variant="ghost" onClick={() => questions.remove(i)}>Remove question</Button>
            </fieldset>
          ))}
          <div className="flex gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => questions.append({ id: crypto.randomUUID(), prompt: "", type: "text", options: "", correct: "", required: true, points: 1 })}
            >
              Add question
            </Button>
            <Button disabled={form.formState.isSubmitting} type="submit">Save form</Button>
          </div>
        </form>
      </Form>
    </details>
  );
}
