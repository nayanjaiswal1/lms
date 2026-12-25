"use client";

import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { ActionButton } from "@/components/cohort/action-button";
import { SubmittedWork } from "@/components/cohort/submitted-work";
import { approveShowcaseAction, gradeSubmissionAction } from "@/lib/cohort/actions";
import type { Homework, Submission } from "@/lib/cohort/types";

interface SubmissionGraderProps {
  groupId: string;
  homework: Homework;
  submission: Submission;
}

export function SubmissionGrader({ groupId, homework, submission }: SubmissionGraderProps) {
  const form = useForm({ defaultValues: { score: submission.raw_score?.toString() ?? "", feedback: submission.feedback ?? "" } });

  const onSubmit = form.handleSubmit(async (v) => {
    const score = Number(v.score);
    if (v.score.trim() === "" || !(score >= 0 && score <= homework.max_points)) {
      form.setError("score", { message: `Use 0 to ${homework.max_points}` });
      return;
    }
    const result = await gradeSubmissionAction(groupId, homework.id, submission.id, { score, feedback: v.feedback });
    if (result.error) toast.error(result.error);
    else toast.success("Grade saved.");
  });

  return (
    <details className="card-base p-4">
      <summary className="flex cursor-pointer flex-wrap items-center gap-2">
        <span className="font-medium">{submission.name}</span>
        {submission.is_late && <Badge variant="outline">Late</Badge>}
        {submission.peer_total > 0 && (
          <Badge variant="outline">Peers: {submission.peer_rating ?? "–"} / 5 ({submission.peer_done} of {submission.peer_total})</Badge>
        )}
        <Badge className="ml-auto" variant={submission.graded_at ? "default" : "secondary"}>
          {submission.graded_at ? `${submission.score} / ${homework.max_points}` : "Not graded"}
        </Badge>
      </summary>
      <div className="mt-4 flex flex-col gap-4">
        <SubmittedWork body={submission.body} linkUrl={submission.link_url} />
        <Form {...form}>
          <form noValidate className="form-stack" onSubmit={onSubmit}>
            <FormInputField
              control={form.control}
              description={submission.is_late ? `${homework.late_penalty_percent}% is taken off because it's late.` : undefined}
              label={`Score (0 to ${homework.max_points})`}
              name="score"
              type="number"
            />
            <FormTextareaField control={form.control} label="Feedback" name="feedback" rows={3} />
            <Button className="w-fit" disabled={form.formState.isSubmitting} size="sm" type="submit">Save grade</Button>
          </form>
        </Form>
        {submission.showcase_requested && (
          <ActionButton
            className="w-fit"
            run={() => approveShowcaseAction(groupId, homework.id, submission.id, !submission.showcase_approved)}
            size="sm"
            variant="outline"
          >
            {submission.showcase_approved ? "Remove from the public showcase" : "Approve for the public showcase"}
          </ActionButton>
        )}
      </div>
    </details>
  );
}
