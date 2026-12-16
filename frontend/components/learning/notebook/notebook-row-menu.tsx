"use client";

import { useState, useTransition } from "react";
import { Pencil } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { restructureNotebookAction, undoNotebookAction } from "@/app/(app)/learning/(hub)/subjects/actions";

interface Props {
  subject: string;
  topic?: string;
  subjects: string[];
  topics: string[];
}

type Mode = "edit" | "delete";
type Req = Parameters<typeof restructureNotebookAction>[0];

function Choices({ items, onPick, pending }: { items: string[]; onPick: (to: string) => void; pending: boolean }) {
  return (
    <ul className="flex max-h-48 flex-col gap-0.5 overflow-y-auto rounded-md border p-1">
      {items.map((c) => (
        <li key={c}>
          <Button className="w-full justify-start" disabled={pending} onClick={() => onPick(c)} size="sm" variant="ghost">{c}</Button>
        </li>
      ))}
    </ul>
  );
}

export function NotebookRowMenu({ subject, topic, subjects, topics }: Props) {
  const [mode, setMode] = useState<Mode | null>(null);
  const [pending, start] = useTransition();
  const name = topic ?? subject;
  const close = () => setMode(null);

  function run(req: Req) {
    start(async () => {
      const result = await restructureNotebookAction(req);
      close();
      if (!result.ok) {
        toast.error(result.error);
        return;
      }
      toast.success(result.label ?? "Done", {
        action: {
          label: "Undo",
          onClick: () => void undoNotebookAction().then((r) => (r.ok ? toast.success("Undone") : toast.error(r.error))),
        },
      });
    });
  }

  const rename = (to: string) => run(topic ? { op: "rename_topic", topic, to_topic: to } : { op: "rename_subject", subject, to_subject: to });
  const merge = (to: string) => run(topic ? { op: "rename_topic", topic, to_topic: to } : { op: "rename_subject", subject, to_subject: to });
  const move = (to: string) => run({ op: "move_topic", topic, to_subject: to });
  const mergeChoices = topic ? topics.filter((t) => t !== topic) : subjects.filter((x) => x !== subject);
  const moveChoices = subjects.filter((x) => x !== subject);

  return (
    <>
      <Button aria-label={`Edit ${name}`} className="size-7" onClick={() => setMode("edit")} size="icon" variant="ghost">
        <Pencil aria-hidden className="size-3.5" />
      </Button>

      <Dialog onOpenChange={(o) => !o && close()} open={mode === "edit"}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit {name}</DialogTitle>
            <DialogDescription>Changes can be undone for 15 minutes.</DialogDescription>
          </DialogHeader>
          <form
            className="flex flex-col gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              const to = (e.currentTarget.elements.namedItem("name") as HTMLInputElement).value.trim();
              if (to && to !== name) rename(to);
            }}
          >
            <label className="text-sm font-medium" htmlFor="notebook-name">Name</label>
            <div className="flex gap-2">
              <Input autoComplete="off" defaultValue={name} id="notebook-name" maxLength={80} name="name" />
              <Button disabled={pending} type="submit">Save</Button>
            </div>
            <p className="text-xs text-muted-foreground">Using a name that already exists merges the two.</p>
          </form>
          {topic && moveChoices.length > 0 && (
            <details className="flex flex-col gap-2">
              <summary className="cursor-pointer text-sm font-medium">Move to another subject</summary>
              <div className="mt-2"><Choices items={moveChoices} onPick={move} pending={pending} /></div>
            </details>
          )}
          {mergeChoices.length > 0 && (
            <details>
              <summary className="cursor-pointer text-sm font-medium">{topic ? "Merge into another topic" : "Merge into another subject"}</summary>
              <div className="mt-2"><Choices items={mergeChoices} onPick={merge} pending={pending} /></div>
            </details>
          )}
          {topic && (
            <div className="border-t pt-4">
              <Button onClick={() => setMode("delete")} variant="outline">Delete topic</Button>
            </div>
          )}
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        confirmLabel="Delete topic"
        description="Its notes, questions and history are removed. You can undo this for 15 minutes."
        destructive
        onConfirm={() => topic && run({ op: "delete_topic", topic })}
        onOpenChange={(o) => !o && close()}
        open={mode === "delete"}
        pending={pending}
        title={`Delete ${name}?`}
      />
    </>
  );
}
