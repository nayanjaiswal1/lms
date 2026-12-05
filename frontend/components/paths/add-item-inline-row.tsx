"use client";

import { useActionState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { PlanFields } from "@/components/paths/path-item-fields";
import { DIFFICULTY_OPTIONS, PATH_PLAN_COPY } from "@/lib/constants";
import { addPathItemAction } from "@/lib/paths/actions";
import { announceAddOutcome } from "@/lib/paths/add-outcome";
import { readItemForm, type FieldErrors } from "@/lib/paths/plan";
import type { Difficulty } from "@/lib/server/paths";

interface AddItemInlineRowProps {
  pathId: string;
  cancelHref: string;
}

interface State {
  error?: string;
  fieldErrors?: FieldErrors;
}

export function AddItemInlineRow({ pathId, cancelHref }: AddItemInlineRowProps) {
  const router = useRouter();

  const [state, formAction, pending] = useActionState<State | null, FormData>(
    async (_prev, fd) => {
      const { values, errors } = readItemForm(fd);
      if (Object.keys(errors).length > 0) return { fieldErrors: errors };

      const category = (fd.get("category") as string)?.trim();
      const difficulty = (fd.get("difficulty") as string)?.trim();

      const result = await addPathItemAction(pathId, {
        title: values.title,
        category: category || undefined,
        difficulty: (difficulty as Difficulty) || undefined,
        external_url: values.external_url ?? undefined,
        day_offset: values.day_offset ?? undefined,
        cue_text: values.cue_text ?? undefined,
        estimated_minutes: values.estimated_minutes ?? undefined,
      });
      if (!result.ok) return { error: result.error, fieldErrors: result.fieldErrors };
      announceAddOutcome(result.data);
      router.push(cancelHref);
      return null;
    },
    null,
  );

  const fieldErrors = state?.fieldErrors;
  const hasPlanError = Boolean(fieldErrors?.day_offset ?? fieldErrors?.cue_text ?? fieldErrors?.estimated_minutes);
  const first = fieldErrors?.title ?? fieldErrors?.external_url;

  return (
    <div className="rounded-md border border-primary/30 bg-primary/5 p-3">
      <form action={formAction} className="flex flex-col gap-2 md:flex-row md:flex-wrap md:items-start" id="inline-add-item-form">
        <Input aria-label="Problem title" required className="md:flex-1" disabled={pending} name="title" placeholder="Problem title" />
        <Input aria-label="Problem URL" className="md:w-56" disabled={pending} name="external_url" placeholder="Problem URL" type="url" />
        <Input className="md:w-40" disabled={pending} name="category" placeholder="Category" />
        <Select disabled={pending} name="difficulty">
          <SelectTrigger className="md:w-32">
            <SelectValue placeholder="Difficulty" />
          </SelectTrigger>
          <SelectContent>
            {DIFFICULTY_OPTIONS.map((d) => (
              <SelectItem key={d.value} value={d.value}>
                {d.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="flex gap-2 shrink-0">
          <Button disabled={pending} size="sm" type="submit">
            {pending ? "Adding…" : "Add"}
          </Button>
          <Button asChild disabled={pending} size="sm" variant="ghost">
            <Link href={cancelHref}>Cancel</Link>
          </Button>
        </div>
        <details className="md:basis-full" open={hasPlanError || undefined}>
          <summary className="cursor-pointer select-none text-xs text-muted-foreground hover:text-foreground">
            {PATH_PLAN_COPY.disclosure}
          </summary>
          <div className="mt-2">
            <PlanFields disabled={pending} errors={fieldErrors} idPrefix="add-item" />
          </div>
        </details>
      </form>
      {first && (
        <p className="mt-2 text-sm text-destructive" role="alert">
          {first}
        </p>
      )}
      {state?.error && <p className="text-sm text-destructive mt-2">{state.error}</p>}
    </div>
  );
}
