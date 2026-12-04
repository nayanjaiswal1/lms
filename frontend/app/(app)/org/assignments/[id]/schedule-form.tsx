"use client";

import { useRouter } from "next/navigation";
import { useActionState } from "react";
import { toast } from "sonner";

import { deleteAssignmentAction, updateAssignmentAction } from "@/app/actions/assignment-actions";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { dateInputFromDue, dueFromDateInput, type Assignment } from "@/lib/orgs/assignments";
import type { ActionResult } from "@/lib/server/api";

/** Change the due date and reminder, or remove the assignment (recipients stay enrolled). */
export function ScheduleForm({ assignment, backHref }: { assignment: Assignment; backHref: string }) {
  const router = useRouter();
  const [state, save, saving] = useActionState<ActionResult, FormData>(async (_prev, form) => {
    const result = await updateAssignmentAction(assignment.id, {
      due_at: dueFromDateInput((form.get("due") as string | null) ?? ""),
      remind_days_before: Number(form.get("remind") ?? 3),
    });
    if (result.ok) toast.success("Saved.");
    return result;
  }, {});
  const [removed, remove, removing] = useActionState<ActionResult, FormData>(async () => {
    const result = await deleteAssignmentAction(assignment.id);
    if (result.ok) router.push(backHref);
    return result;
  }, {});

  return (
    <div className="flex flex-wrap items-end gap-3">
      <form action={save} className="flex flex-wrap items-end gap-3">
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
      <form action={remove}>
        <Button className="touch-target" disabled={removing} type="submit" variant="ghost">
          Remove assignment
        </Button>
      </form>
      {(state.error || removed.error) && (
        <p className="w-full text-sm text-destructive" role="alert">{state.error ?? removed.error}</p>
      )}
    </div>
  );
}
