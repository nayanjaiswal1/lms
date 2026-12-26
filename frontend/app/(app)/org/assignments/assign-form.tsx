"use client";

import { useActionState, useState } from "react";
import Link from "next/link";
import { toast } from "sonner";

import { createAssignmentAction } from "@/app/actions/assignment-actions";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { dueFromDateInput, type AssignmentOption, type AssignmentOptions } from "@/lib/orgs/assignments";
import ROUTES from "@/lib/routes";
import type { ActionResult } from "@/lib/server/api";

const MAX_ASSIGNEES = 100;

export function AssignForm({ options }: { options: AssignmentOptions }) {
  const [contentType, setContentType] = useState<"course" | "path">("course");
  const [assigneeType, setAssigneeType] = useState<"group" | "user">("group");
  const [contentId, setContentId] = useState("");
  const [picked, setPicked] = useState<string[]>([]);

  const contents: AssignmentOption[] = contentType === "course" ? options.courses : options.paths;
  const assignees: AssignmentOption[] = assigneeType === "group" ? options.groups : options.members;
  const toggle = (id: string) =>
    setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : p.length < MAX_ASSIGNEES ? [...p, id] : p));

  const [state, submit, pending] = useActionState<ActionResult<{ ids: string[] }>, FormData>(async (_prev, form) => {
    const result = await createAssignmentAction({
      content_type: contentType,
      content_id: contentId,
      assignee_type: assigneeType,
      assignee_ids: picked,
      due_at: dueFromDateInput((form.get("due") as string | null) ?? ""),
      remind_days_before: Number(form.get("remind") ?? 3),
    });
    if (result.ok) {
      toast.success("Assigned. Recipients are enrolled.");
      setPicked([]);
    }
    return result;
  }, {});

  return (
    <form action={submit} className="space-y-4 rounded-xl border border-border p-4" onReset={(e) => e.preventDefault()}>
      <div className="grid-responsive-4 items-end gap-3">
        <Field label="What to assign">
          <Select
            onValueChange={(v) => {
              setContentType(v as "course" | "path");
              setContentId("");
            }}
            value={contentType}
          >
            <SelectTrigger aria-label="Content type"><SelectValue>{contentType === "course" ? "Course" : "Path"}</SelectValue></SelectTrigger>
            <SelectContent>
              <SelectItem value="course">Course</SelectItem>
              <SelectItem value="path">Path</SelectItem>
            </SelectContent>
          </Select>
        </Field>
        <Field label={contentType === "course" ? "Course" : "Path"}>
          <Select onValueChange={setContentId} value={contentId}>
            <SelectTrigger aria-label="Content"><SelectValue placeholder="Choose…" /></SelectTrigger>
            <SelectContent>
              {contents.map((o) => <SelectItem key={o.id} value={o.id}>{o.label}</SelectItem>)}
            </SelectContent>
          </Select>
        </Field>
        <Field label="Due date (optional)">
          <Input aria-label="Due date" name="due" type="date" />
        </Field>
        <Field label="Remind (days before)">
          <Input aria-label="Remind days before" defaultValue={3} max={30} min={0} name="remind" type="number" />
        </Field>
      </div>

      <div className="flex flex-col gap-2">
        <span className="text-xs text-muted-foreground">Assign to</span>
        <div className="flex items-center gap-3">
          <Select
            onValueChange={(v) => {
              setAssigneeType(v as "group" | "user");
              setPicked([]);
            }}
            value={assigneeType}
          >
            <SelectTrigger aria-label="Assignee type" className="w-40"><SelectValue>{assigneeType === "group" ? "Groups" : "People"}</SelectValue></SelectTrigger>
            <SelectContent>
              <SelectItem value="group">Groups</SelectItem>
              <SelectItem value="user">People</SelectItem>
            </SelectContent>
          </Select>
          <span className="text-xs text-muted-foreground">{picked.length} chosen (max {MAX_ASSIGNEES})</span>
        </div>
        <ul className="max-h-56 overflow-y-auto rounded-md border border-border">
          {assignees.length === 0 && <li className="p-3 text-sm text-muted-foreground">{assigneeType === "group" ? <>No groups yet. <Link className="text-primary underline" href={ROUTES.GROUPS}>Create one</Link> first.</> : "No members yet."}</li>}
          {assignees.map((o) => (
            <li key={o.id}>
              <label className="touch-target flex cursor-pointer items-center justify-start gap-3 px-3 text-sm hover:bg-muted">
                <input checked={picked.includes(o.id)} onChange={() => toggle(o.id)} type="checkbox" />
                <span className="truncate">{o.label}</span>
              </label>
            </li>
          ))}
        </ul>
      </div>

      {state.error && <p className="text-sm text-destructive" role="alert">{state.error}</p>}
      <Button className="self-start" disabled={pending || !contentId || picked.length === 0} type="submit">
        {pending ? "Assigning…" : "Assign"}
      </Button>
    </form>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-xs text-muted-foreground">{label}</span>
      {children}
    </div>
  );
}
