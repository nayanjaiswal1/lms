"use client";

import { useActionState } from "react";
import { toast } from "sonner";

import { deleteAssignmentAction, updateAssignmentAction } from "@/app/actions/assignment-actions";
import { ActionButton } from "@/components/cohort/action-button";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { dateInputFromDue, dueFromDateInput, type Assignment } from "@/lib/orgs/assignments";
import type { ActionResult } from "@/lib/server/api";

export function ScheduleForm({ assignment, backHref }: { assignment: Assignment; backHref: string }) {
  const [state, save, saving] = useActionState<ActionResult, FormData>(async (_prev, form) => {
    const result = await updateAssignmentAction(assignment.id, {
      due_at: dueFromDateInput((form.get("due") as string | null) ?? ""),
      remind_days_before: Number(form.get("remind") ?? 3),
    });
    if (result.ok) toast.success("Saved.");
    return result;
  }, {});

  return (
    <div className="flex flex-wrap items-end gap-3">
      <form action={save} className="flex flex-wrap items-end gap-3" onReset={(e) => state.error && e.preventDefault()}>
        <label className="flex flex-col gap-1.5 text-xs text-muted-foreground" htmlFor="schedule-due">
          Due date
          <Input defaultValue={dateInputFromDue(assignment.due_at)} id="schedule-due" name="due" type="date" />
        </label>
        <label className="flex flex-col gap-1.5 text-xs text-muted-foreground" htmlFor="schedule-remind">
          Remind (days before)
          <Input defaultValue={assignment.remind_days_before} id="schedule-remind" max={30} min={0} name="remind" type="number" />
        </label>
        <Button className="touch-target" disabled={saving} type="submit" variant="outline">
          {saving ? "Saving…" : "Save"}
        </Button>
      </form>
      <ActionButton
        className="touch-target text-destructive hover:text-destructive"
        confirm={{ title: "Remove this assignment?", description: "Learners stay enrolled and keep their progress, but the due date and reminders stop.", label: "Remove assignment" }}
        run={() => deleteAssignmentAction(assignment.id)}
        success="Assignment removed."
        successHref={backHref}
        variant="ghost"
      >
        Remove assignment
      </ActionButton>
      {state.error && <p className="w-full text-sm text-destructive" role="alert">{state.error}</p>}
    </div>
  );
}
