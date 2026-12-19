"use client";

import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { updateQuestionAction } from "@/lib/questions/actions";
import type { QuestionDetail } from "@/lib/questions/types";

type Field = "title" | "answer" | "notes";
type Patch = Partial<Record<Field, string>>;

const FLAT = "w-full resize-none rounded-none border-0 bg-transparent p-0 shadow-none field-sizing-content focus-visible:ring-0";

export function QuestionDocument({ q }: { q: QuestionDetail }) {
  const [status, setStatus] = useState<"saved" | "editing">("saved");
  const saver = useMemo(
    () =>
      new DebouncedSaver<Patch>(
        async (patch) => {
          const res = await updateQuestionAction(q.id, patch as Patch);
          if (res.ok) setStatus("saved");
          return { ok: Boolean(res.ok), error: res.error };
        },
        { onError: (message) => toast.error(message) },
      ),
    [q.id],
  );
  useEffect(() => saver.flushWhenHidden(), [saver]);
  const edit = (field: Field, value: string) => {
    setStatus("editing");
    saver.queue({ [field]: value });
  };

  return (
    <div className="flex flex-col gap-6" onBlur={() => void saver.flush()}>
      <div className="flex items-start gap-3">
        <Input
          aria-label="Title"
          className={`${FLAT} page-title h-auto min-w-0 flex-1 text-pretty`}
          defaultValue={q.title}
          maxLength={500}
          onChange={(e) => edit("title", e.target.value)}
        />
        <span aria-live="polite" className="mt-3 shrink-0 text-xs text-muted-foreground">
          {status === "saved" ? "Saved" : "Unsaved…"}
        </span>
      </div>
      <section aria-label="Answer" className="flex flex-col gap-1">
        <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Answer</h2>
        <Textarea
          aria-label="Answer"
          className={`${FLAT} min-h-24`}
          defaultValue={q.answer}
          maxLength={20000}
          onChange={(e) => edit("answer", e.target.value)}
          placeholder="Write the answer…"
        />
      </section>
      <section aria-label="Notes" className="flex flex-col gap-1">
        <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Notes</h2>
        <Textarea
          aria-label="Notes"
          className={`${FLAT} min-h-24`}
          defaultValue={q.notes}
          maxLength={20000}
          onChange={(e) => edit("notes", e.target.value)}
          placeholder="Your own notes, examples, links…"
        />
      </section>
    </div>
  );
}
