"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { ActionButton } from "@/components/cohort/action-button";
import { SubmittedWork } from "@/components/cohort/submitted-work";
import { requestShowcaseAction, submitHomeworkAction } from "@/lib/cohort/actions";
import type { Homework, Submission } from "@/lib/cohort/types";
import { formatDate } from "@/lib/tickets/format";

interface SubmissionPanelProps {
  groupId: string;
  homework: Homework;
  submission: Submission | null;
}

export function SubmissionPanel({ groupId, homework, submission }: SubmissionPanelProps) {
  const [openedAt] = useState(() => Date.now());
  const form = useForm({ defaultValues: { body: submission?.body ?? "", link_url: submission?.link_url ?? "" } });
  const overdue = Date.parse(homework.due_at) < openedAt;
  const closed = Boolean(submission?.graded_at) || (overdue && !homework.allow_late);

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await submitHomeworkAction(groupId, homework.id, v);
    if (result.error) toast.error(result.error);
    else toast.success("Handed in.");
  });

  return (
    <section className="card-base flex flex-col gap-4 p-5">
      <h3 className="subsection-title">Your work</h3>
      {submission && (
        <p className="text-sm text-muted-foreground">
          Handed in {formatDate(submission.submitted_at)}{submission.is_late ? " (late)" : ""}
        </p>
      )}
      {submission?.graded_at && (
        <div className="rounded-lg border border-border p-4">
          <p className="font-medium">Score: {submission.score} / {homework.max_points}</p>
          {submission.is_late && submission.raw_score !== submission.score && (
            <p className="text-sm text-muted-foreground">{submission.raw_score} before the late penalty</p>
          )}
          {submission.feedback && <p className="mt-2 whitespace-pre-wrap text-sm">{submission.feedback}</p>}
        </div>
      )}
      {closed ? (
        submission ? <SubmittedWork body={submission.body} linkUrl={submission.link_url} /> : <p className="text-sm text-muted-foreground">The due date has passed.</p>
      ) : (
        <Form {...form}>
          <form noValidate className="form-stack" onSubmit={onSubmit}>
            <FormTextareaField control={form.control} label="Answer" name="body" rows={8} />
            <FormInputField control={form.control} label="Link (optional)" name="link_url" placeholder="https://…" type="url" />
            <Button className="w-fit" disabled={form.formState.isSubmitting} type="submit">
              {form.formState.isSubmitting ? "Saving…" : submission ? "Update" : overdue ? "Hand in late" : "Hand in"}
            </Button>
          </form>
        </Form>
      )}
      {submission && homework.kind === "project" && (
        <div className="flex flex-wrap items-center gap-3 border-t border-border pt-4">
          <p className="text-sm text-muted-foreground">
            {submission.showcase_approved
              ? "Your project is on the public showcase page with your name."
              : submission.showcase_requested
                ? "Waiting for your mentor to approve it for the public showcase page."
                : "You can ask to show this project and your name on the public showcase page."}
          </p>
          <ActionButton run={() => requestShowcaseAction(groupId, homework.id, !submission.showcase_requested)} size="sm" variant="outline">
            {submission.showcase_requested ? "Don't show it" : "Ask to show it"}
          </ActionButton>
        </div>
      )}
    </section>
  );
}
