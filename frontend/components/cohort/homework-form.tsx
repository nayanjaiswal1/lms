"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { saveHomeworkAction } from "@/lib/cohort/actions";
import type { Homework } from "@/lib/cohort/types";
import { toLocalInput } from "@/lib/local-datetime";
import ROUTES from "@/lib/routes";

const schema = z.object({
  title: z.string().trim().min(1, "Give it a title").max(200),
  instructions: z.string().max(20000),
  kind: z.enum(["assignment", "project"]),
  max_points: z.coerce.number().int().min(1).max(1000),
  due_at: z.string().min(1, "Choose a due date"),
  allow_late: z.boolean(),
  late_penalty_percent: z.coerce.number().int().min(0).max(100),
  peer_review_required: z.boolean(),
  min_peer_reviews: z.coerce.number().int().min(1).max(5),
});
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

const KINDS = [
  { value: "assignment", label: "Assignment" },
  { value: "project", label: "Project" },
];

interface HomeworkFormProps {
  groupId: string;
  homework: Homework | null;
}

export function HomeworkForm({ groupId, homework }: HomeworkFormProps) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(schema),
    defaultValues: homework
      ? { ...homework, due_at: toLocalInput(homework.due_at) }
      : { title: "", instructions: "", kind: "assignment", max_points: 100, due_at: "", allow_late: false, late_penalty_percent: 20, peer_review_required: false, min_peer_reviews: 2 },
  });
  const allowLate = useWatch({ control: form.control, name: "allow_late" });
  const peerReview = useWatch({ control: form.control, name: "peer_review_required" });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveHomeworkAction(groupId, homework?.id ?? null, { ...v, due_at: new Date(v.due_at).toISOString() });
    if (result.error || !result.data) {
      toast.error(result.error ?? "Couldn't save the homework.");
      return;
    }
    setOpen(false);
    if (!homework) router.push(ROUTES.groupHomework(groupId, result.data.id));
  });

  if (!open) {
    return <Button className="self-start" variant={homework ? "outline" : "default"} onClick={() => setOpen(true)}>{homework ? "Edit" : "Add homework"}</Button>;
  }
  return (
    <Form {...form}>
      <form noValidate className="card-base form-stack p-5" onSubmit={onSubmit}>
        <FormInputField control={form.control} label="Title" name="title" />
        <FormTextareaField control={form.control} label="Instructions" name="instructions" rows={6} />
        <div className="grid gap-4 sm:grid-cols-3">
          <FormSelectField control={form.control} label="Type" name="kind" options={KINDS} />
          <FormInputField control={form.control} label="Points" min={1} name="max_points" type="number" />
          <FormInputField control={form.control} label="Due" name="due_at" type="datetime-local" />
        </div>
        <FormSwitchField control={form.control} label="Accept late work" name="allow_late" />
        {allowLate && <FormInputField control={form.control} label="Points taken off late work (%)" min={0} name="late_penalty_percent" type="number" />}
        <FormSwitchField control={form.control} description="After the due date, students review each other's work without names." label="Peer review" name="peer_review_required" />
        {peerReview && <FormInputField control={form.control} label="Reviewers for each student" max={5} min={1} name="min_peer_reviews" type="number" />}
        <div className="flex gap-2">
          <Button disabled={form.formState.isSubmitting} type="submit">{form.formState.isSubmitting ? "Saving…" : "Save"}</Button>
          <Button type="button" variant="ghost" onClick={() => setOpen(false)}>Cancel</Button>
        </div>
      </form>
    </Form>
  );
}
