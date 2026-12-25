"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { SubmittedWork } from "@/components/cohort/submitted-work";
import { saveReviewAction } from "@/lib/cohort/actions";
import type { ReviewTask } from "@/lib/cohort/types";

const RATINGS = [
  { value: "5", label: "5 – Excellent" },
  { value: "4", label: "4 – Good" },
  { value: "3", label: "3 – Fine" },
  { value: "2", label: "2 – Needs work" },
  { value: "1", label: "1 – Incomplete" },
];

const schema = z.object({
  rating: z.string().min(1, "Choose a rating"),
  feedback: z.string().trim().min(1, "Write some feedback").max(5000),
});

interface PeerReviewFormProps {
  groupId: string;
  homeworkId: string;
  index: number;
  task: ReviewTask;
}

export function PeerReviewForm({ groupId, homeworkId, index, task }: PeerReviewFormProps) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { rating: task.rating?.toString() ?? "", feedback: task.feedback ?? "" } });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveReviewAction(groupId, homeworkId, task.id, { rating: Number(v.rating), feedback: v.feedback });
    if (result.error) toast.error(result.error);
    else toast.success("Review saved.");
  });

  return (
    <details className="card-base p-4" open={!task.reviewed_at}>
      <summary className="cursor-pointer font-medium">Work {index}{task.reviewed_at ? " (reviewed)" : ""}</summary>
      <div className="mt-4 flex flex-col gap-4">
        <SubmittedWork body={task.body} linkUrl={task.link_url} />
        <Form {...form}>
          <form noValidate className="form-stack" onSubmit={onSubmit}>
            <FormSelectField control={form.control} label="Rating" name="rating" options={RATINGS} placeholder="Choose" />
            <FormTextareaField control={form.control} label="Feedback" name="feedback" rows={3} />
            <Button className="w-fit" disabled={form.formState.isSubmitting} size="sm" type="submit">Save review</Button>
          </form>
        </Form>
      </div>
    </details>
  );
}
