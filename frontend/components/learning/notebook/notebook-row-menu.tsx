"use client";

import { useState, useTransition } from "react";
import Link from "next/link";
import { FilePlus, FileText, FolderInput, Merge, MessageSquarePlus, Pencil, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
  ContextMenuTrigger,
} from "@nayanjaiswal1/kit/ui/context-menu";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { restructureNotebookAction, undoNotebookAction } from "@/app/(app)/learning/(hub)/subjects/actions";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { NewPageDialog } from "@/components/learning/notebook/new-page-dialog";
import { notesHref } from "@/lib/learning/notebook";
import { cn } from "@/lib/utils";

interface Props {
  subject: string;
  /** Set for a page row; unset for a folder row. */
  topic?: string;
  pages: { subject: string; concept: string }[];
  /** False without the notes feature: no Open notes / New page. */
  notes?: boolean;
  children: React.ReactNode;
}

type Mode = "rename" | "merge" | "delete" | "new-page" | "add-question";
type Req = Parameters<typeof restructureNotebookAction>[0];

const MAX_SUBMENU = 12;
// VS Code-sized menu: dense rows, 13px text, small icons.
const MENU = "w-48 text-[13px] [&_[role=menuitem]]:py-1 [&_[role=menuitem]]:text-[13px] [&_svg]:size-3.5";

/** Run one notebook restructure and offer Undo in the toast. */
export async function restructure(req: Req): Promise<boolean> {
  const result = await restructureNotebookAction(req);
  if (!result.ok) {
    toast.error(result.error);
    return false;
  }
  toast.success(result.label ?? "Done", {
    action: { label: "Undo", onClick: () => void undoNotebookAction().then((r) => (r.ok ? toast.success("Undone") : toast.error(r.error))) },
  });
  return true;
}

// VS Code-style right-click menu on an explorer row (long-press on touch, Menu key on keyboard).
export function NotebookRowMenu({ subject, topic, pages, notes = true, children }: Props) {
  const [mode, setMode] = useState<Mode | null>(null);
  const [pending, start] = useTransition();
  const name = topic ?? subject;
  const close = () => setMode(null);
  const subjects = [...new Set(pages.map((p) => p.subject))].sort();
  const topics = pages.map((p) => p.concept);

  function run(req: Req) {
    start(async () => {
      await restructure(req);
      close();
    });
  }
  // Renaming onto an existing name merges the two, so merge is a rename with a pick list.
  const rename = (to: string) => run(topic ? { op: "rename_topic", topic, to_topic: to } : { op: "rename_subject", subject, to_subject: to });
  const otherFolders = subjects.filter((x) => x !== subject);
  const mergeChoices = topic ? pages.filter((p) => p.subject === subject && p.concept !== topic).map((p) => p.concept) : otherFolders;

  return (
    <>
      <ContextMenu>
        <ContextMenuTrigger asChild>{children}</ContextMenuTrigger>
        <ContextMenuContent className={MENU}>
          {topic ? (
            <>
              {notes && (
                <ContextMenuItem asChild>
                  <Link href={notesHref(subject, topic)}><FileText aria-hidden /> Open notes</Link>
                </ContextMenuItem>
              )}
              <ContextMenuItem onSelect={() => setMode("add-question")}><MessageSquarePlus aria-hidden /> Add question</ContextMenuItem>
            </>
          ) : (
            notes && <ContextMenuItem onSelect={() => setMode("new-page")}><FilePlus aria-hidden /> New page</ContextMenuItem>
          )}
          <ContextMenuSeparator />
          <ContextMenuItem onSelect={() => setMode("rename")}><Pencil aria-hidden /> Rename…</ContextMenuItem>
          {topic && otherFolders.length > 0 && (
            <ContextMenuSub>
              <ContextMenuSubTrigger><FolderInput aria-hidden /> Move to</ContextMenuSubTrigger>
              <ContextMenuSubContent className={cn(MENU, "max-h-80 overflow-y-auto")}>
                {otherFolders.map((f) => (
                  <ContextMenuItem key={f} onSelect={() => run({ op: "move_topic", topic, to_subject: f })}>{f}</ContextMenuItem>
                ))}
              </ContextMenuSubContent>
            </ContextMenuSub>
          )}
          {mergeChoices.length > 0 &&
            (mergeChoices.length <= MAX_SUBMENU ? (
              <ContextMenuSub>
                <ContextMenuSubTrigger><Merge aria-hidden /> Merge into</ContextMenuSubTrigger>
                <ContextMenuSubContent className={cn(MENU, "max-h-80 overflow-y-auto")}>
                  {mergeChoices.map((m) => (
                    <ContextMenuItem key={m} onSelect={() => rename(m)}>{m}</ContextMenuItem>
                  ))}
                </ContextMenuSubContent>
              </ContextMenuSub>
            ) : (
              <ContextMenuItem onSelect={() => setMode("merge")}><Merge aria-hidden /> Merge into…</ContextMenuItem>
            ))}
          {topic && (
            <>
              <ContextMenuSeparator />
              <ContextMenuItem onSelect={() => setMode("delete")} variant="destructive"><Trash2 aria-hidden /> Delete</ContextMenuItem>
            </>
          )}
        </ContextMenuContent>
      </ContextMenu>

      <Dialog onOpenChange={(o) => !o && close()} open={mode === "rename" || mode === "merge"}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{mode === "merge" ? `Merge ${name} into…` : `Rename ${name}`}</DialogTitle>
            <DialogDescription>
              {mode === "merge" ? "Its notes and questions move into the one you pick." : "Using a name that already exists merges the two."} You can undo for 15 minutes.
            </DialogDescription>
          </DialogHeader>
          <form
            className="flex gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              const to = (e.currentTarget.elements.namedItem("name") as HTMLInputElement).value.trim();
              if (to && to !== name) rename(to);
            }}
          >
            <Input aria-label="Name" autoComplete="off" defaultValue={mode === "merge" ? "" : name} list={mode === "merge" ? "row-merge" : undefined} maxLength={topic ? 80 : 60} name="name" />
            <datalist id="row-merge">{mergeChoices.map((m) => <option key={m} value={m} />)}</datalist>
            <Button disabled={pending} type="submit">{mode === "merge" ? "Merge" : "Rename"}</Button>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        confirmLabel="Delete page"
        description="Its notes, questions and history are removed. You can undo this for 15 minutes."
        destructive
        onConfirm={() => topic && run({ op: "delete_topic", topic })}
        onOpenChange={(o) => !o && close()}
        open={mode === "delete"}
        pending={pending}
        title={`Delete ${name}?`}
      />
      {mode === "new-page" && <NewPageDialog onOpenChange={(o) => !o && close()} open pages={pages} subject={subject} />}
      {mode === "add-question" && <AddQuestionDialog onOpenChange={(o) => !o && close()} open topic={topic} topics={topics} />}
    </>
  );
}
