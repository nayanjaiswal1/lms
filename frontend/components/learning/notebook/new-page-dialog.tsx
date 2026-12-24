"use client";

import { useState, useTransition } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { createPageAction } from "@/app/(app)/learning/(hub)/subjects/actions";
import ROUTES from "@/lib/routes";
import { notesHref } from "@/lib/learning/notebook";

interface Props {
  /** New folder: the folder name starts empty; new page: it starts at the open folder. */
  folder?: boolean;
  subject?: string;
  /** Every existing page with its folder, to catch duplicates before saving. */
  pages: { subject: string; concept: string }[];
  trigger?: React.ReactNode;
  /** Controlled use (from a row's right-click menu). */
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
}

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

// A folder (subject) only exists while it holds a page, so a new folder is made with its first page.
/** A text field from the form; file inputs and missing fields read as "". */
const text = (fd: FormData, key: string) => {
  const v = fd.get(key);
  return typeof v === "string" ? v : "";
};

export function NewPageDialog({ folder, subject, pages, trigger, open: openProp, onOpenChange }: Props) {
  const router = useRouter();
  const [openState, setOpenState] = useState(false);
  const open = openProp ?? openState;
  const setOpen = (o: boolean) => (onOpenChange ?? setOpenState)(o);
  const [pending, start] = useTransition();
  const [error, setError] = useState<React.ReactNode>(null);
  const subjects = [...new Set(pages.map((p) => p.subject))].sort();

  // Names the server would merge or reject: say so here, with a way out.
  function problem(page: { subject: string; concept: string }): React.ReactNode {
    const existing = pages.find((p) => same(p.concept, page.concept));
    if (existing) {
      return (
        <>
          A page named {existing.concept} already exists in {existing.subject}.{" "}
          <Link className="text-primary underline" href={`${ROUTES.LEARNING_SUBJECTS}?topic=${encodeURIComponent(existing.concept)}`} onClick={() => setOpen(false)}>
            Open it
          </Link>
        </>
      );
    }
    if (same(page.concept, page.subject)) return "Give the page a name that differs from its folder.";
    if (folder && subjects.some((x) => same(x, page.subject))) return `The folder ${page.subject.trim()} already exists. Use New page to add to it.`;
    return null;
  }

  function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);
    const page = { subject: text(fd, "subject"), concept: text(fd, "concept"), body: text(fd, "body") };
    const issue = problem(page);
    if (issue) return setError(issue);
    start(async () => {
      const result = await createPageAction(page);
      if (!result.ok) return setError(result.error ?? "Couldn't create the page.");
      router.push(notesHref(result.subject ?? page.subject.trim(), result.concept ?? page.concept.trim()));
      toast.success(`Created ${page.concept.trim()}`);
      setOpen(false);
    });
  }

  return (
    <Dialog onOpenChange={(o) => { setOpen(o); setError(null); }} open={open}>
      {trigger && <DialogTrigger asChild>{trigger}</DialogTrigger>}
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{folder ? "New folder" : "New page"}</DialogTitle>
          <DialogDescription>{folder ? "A folder holds pages, so it starts with its first page and note." : "One idea per page. Its notes and questions live here."}</DialogDescription>
        </DialogHeader>
        <form className="flex flex-col gap-4" onSubmit={submit}>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="np-subject">Folder</Label>
            <Input autoComplete="off" defaultValue={folder ? "" : subject} id="np-subject" list={folder ? undefined : "np-subjects"} maxLength={60} name="subject" placeholder={folder ? "e.g. Networking" : "Pick or type a folder…"} required />
            <datalist id="np-subjects">{subjects.map((s) => <option key={s} value={s} />)}</datalist>
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="np-concept">{folder ? "First page" : "Page"}</Label>
            <Input autoComplete="off" id="np-concept" onChange={() => setError(null)} maxLength={80} name="concept" placeholder="e.g. TCP handshake" required />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="np-body">First note</Label>
            <Textarea id="np-body" name="body" placeholder="What is it, in your own words…" required rows={4} />
          </div>
          {error && <p className="text-sm text-destructive" role="alert">{error}</p>}
          <Button className="self-end" disabled={pending} type="submit">{pending ? "Creating…" : folder ? "Create folder" : "Create page"}</Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
