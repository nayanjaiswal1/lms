"use client";

import { useActionState, useState } from "react";
import { useRouter } from "next/navigation";
import { Plus } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { useIdempotencyKey } from "@nayanjaiswal1/kit/hooks/use-idempotency-key";
import { saveQuestionAction } from "@/lib/questions/actions";
import { IMPORTANCES, formText } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";

interface Props {
  topics: string[];
  topic?: string;
  trigger?: React.ReactNode;
  /** Controlled use, with no trigger (from a notebook row's right-click menu). */
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
}

export function AddQuestionDialog({ topics, topic, trigger, open: openProp, onOpenChange }: Props) {
  const router = useRouter();
  const withKey = useIdempotencyKey();
  const [openState, setOpenState] = useState(false);
  const open = openProp ?? openState;
  const setOpen = (o: boolean) => (onOpenChange ?? setOpenState)(o);
  const [state, action, pending] = useActionState(async (_: string | null, fd: FormData) => {
    const input = {
      title: formText(fd, "title"),
      topic: formText(fd, "topic"),
      importance: formText(fd, "importance") || "medium",
    };
    if (!input.title) return "Write the question first.";
    if (!input.topic) return "Add a concept. Type any name, for example Arrays, and it's created for you.";
    const res = await withKey((key) => saveQuestionAction(input, key));
    if (!res.ok || !res.data) return res.error ?? "Couldn't save the question.";
    if (res.data.duplicate) toast.info("You already have this question. Opening it.");
    setOpen(false);
    router.push(ROUTES.learningQuestion(res.data.question.id));
    return null;
  }, null);

  return (
    <Dialog onOpenChange={setOpen} open={open}>
      {openProp === undefined && (
        <DialogTrigger asChild>
          {trigger ?? <Button><Plus aria-hidden className="me-2 h-4 w-4" />Add question</Button>}
        </DialogTrigger>
      )}
      <DialogContent>
        <DialogHeader><DialogTitle>Add a question</DialogTitle></DialogHeader>
        <form action={action} className="form-stack" onReset={(e) => state && e.preventDefault()}>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="qb-title">Question</Label>
            <Textarea aria-invalid={state ? true : undefined} className="resize-none" id="qb-title" maxLength={500} name="title" rows={3} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="qb-topic">Concept</Label>
              <Input aria-describedby="qb-topic-hint" autoComplete="off" defaultValue={topic} id="qb-topic" list="qb-topics" maxLength={80} name="topic" placeholder={topics.length > 0 ? "Pick or type a concept" : "Type a new concept"} />
              <p className="text-xs text-muted-foreground" id="qb-topic-hint">
                {topics.length > 0 ? "Pick one of yours or type a new one." : "Type any name. It's created when you save."}
              </p>
              <datalist id="qb-topics">{topics.map((t) => <option key={t} value={t} />)}</datalist>
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="qb-imp">Importance</Label>
              <select className="h-9 rounded-md border border-input bg-background px-3 text-sm capitalize" defaultValue="medium" id="qb-imp" name="importance">
                {IMPORTANCES.map((i) => <option key={i} value={i}>{i}</option>)}
              </select>
            </div>
          </div>
          {state && <p className="text-sm text-destructive" role="alert">{state}</p>}
          <p className="text-xs text-muted-foreground">If you already have this question (even worded differently), you&apos;ll be taken to it instead.</p>
          <Button disabled={pending} type="submit">{pending ? "Saving…" : "Save"}</Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
