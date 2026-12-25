"use client";

import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { deleteDraftAction, editDraftAction, publishDraftAction, refineDraftAction, undoDraftAction } from "@/lib/ai-drafts/actions";
import type { AIDraft } from "@/lib/ai-drafts/types";
import ROUTES from "@/lib/routes";

type Panel = "refine" | "edit" | "publish" | "delete" | null;

function PublishedNote({ draft }: { draft: AIDraft }) {
  const slug = draft.result?.course_slug;
  return (
    <p className="card-base p-4 text-sm">
      Published.{" "}
      <Link className="text-primary hover:underline" href={slug ? ROUTES.courseEdit(slug) : ROUTES.QUESTION_BANK}>
        {slug ? "Open the draft course" : "Open the question bank"}
      </Link>
    </p>
  );
}

export function DraftActions({ draft }: { draft: AIDraft }) {
  const router = useRouter();
  const [panel, setPanel] = useState<Panel>(null);
  const [pending, start] = useTransition();
  if (draft.status === "published") return <PublishedNote draft={draft} />;

  const run = (action: () => Promise<{ error?: string }>, done: string, then?: () => void) =>
    start(async () => {
      const { error } = await action();
      if (error) {
        toast.error(error);
        return;
      }
      toast.success(done);
      setPanel(null);
      then?.();
    });

  const submit = (data: FormData) => {
    const text = formString(data, "text");
    if (panel === "refine") {
      run(() => refineDraftAction(draft.id, text), "Draft updated");
      return;
    }
    try {
      const content: unknown = JSON.parse(text);
      run(() => editDraftAction(draft.id, content), "Draft saved");
    } catch {
      toast.error("This is not valid JSON.");
    }
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap gap-2">
        {draft.kind === "lab" ? (
          <Button asChild><a download href={`/api/ai-drafts/${draft.id}/lab`}>Download lab folder</a></Button>
        ) : (
          <Button disabled={pending} onClick={() => setPanel("publish")}>Publish</Button>
        )}
        <Button aria-expanded={panel === "refine"} disabled={pending} variant="outline" onClick={() => setPanel(panel === "refine" ? null : "refine")}>Ask for changes</Button>
        <Button aria-expanded={panel === "edit"} disabled={pending} variant="outline" onClick={() => setPanel(panel === "edit" ? null : "edit")}>Edit source</Button>
        {draft.can_undo && <Button disabled={pending} variant="outline" onClick={() => run(() => undoDraftAction(draft.id), "Went back one version")}>Undo last change</Button>}
        <Button disabled={pending} variant="ghost" onClick={() => setPanel("delete")}>Delete</Button>
      </div>
      {(panel === "refine" || panel === "edit") && (
        <form action={submit} className="card-base form-stack p-5" key={panel}>
          <Label htmlFor="draft-text">{panel === "refine" ? "What should change?" : "Draft source (JSON)"}</Label>
          <Textarea
            required
            className={panel === "edit" ? "font-mono text-sm" : undefined}
            defaultValue={panel === "edit" ? JSON.stringify(draft.content, null, 2) : ""}
            id="draft-text"
            maxLength={panel === "refine" ? 2000 : undefined}
            name="text"
            rows={panel === "edit" ? 20 : 3}
          />
          <Button className="self-start" disabled={pending} type="submit">{pending ? "Working…" : "Apply"}</Button>
        </form>
      )}
      <ConfirmDialog
        confirmLabel="Publish"
        description={[draft.kind === "outline" ? "This creates a draft course that only authors can see." : "This adds the content to your question bank.", ...draft.warnings].join(" ")}
        open={panel === "publish"}
        title="Have you read the whole draft?"
        onConfirm={() => run(() => publishDraftAction(draft.id, draft.warnings.length > 0), "Published")}
        onOpenChange={(open) => setPanel(open ? "publish" : null)}
      />
      <ConfirmDialog
        confirmLabel="Delete"
        description="You can't get it back."
        open={panel === "delete"}
        title="Delete this draft?"
        destructive
        onConfirm={() => run(() => deleteDraftAction(draft.id), "Draft deleted", () => router.push(ROUTES.AI_DRAFTS))}
        onOpenChange={(open) => setPanel(open ? "delete" : null)}
      />
    </div>
  );
}
