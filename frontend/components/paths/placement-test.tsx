"use client";

import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { submitPlacementAction } from "@/lib/adaptive/actions";
import type { PlacementQuestion } from "@/lib/adaptive/types";

interface PlacementTestProps {
  pathId: string;
  questions: PlacementQuestion[];
  onClose: () => void;
}

type Values = Record<string, string | string[] | null>;

export function PlacementTest({ pathId, questions, onClose }: PlacementTestProps) {
  const { register, handleSubmit, formState } = useForm<Values>();

  const onSubmit = handleSubmit(async (values) => {
    const answers = Object.fromEntries(
      questions.map((q) => {
        const value = values[q.id];
        return [q.id, Array.isArray(value) ? value : value ? [value] : []];
      }),
    );
    const result = await submitPlacementAction(pathId, answers);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Test finished. Your path is updated.");
    onClose();
  });

  return (
    <section aria-label="Placement test" className="card-base p-5">
      <p className="mb-4 text-sm text-muted-foreground">Leave a question empty if you don&apos;t know the answer. That gives a better result than guessing.</p>
      <form className="flex flex-col gap-6" onSubmit={onSubmit}>
        {questions.map((q, i) => (
          <fieldset className="flex flex-col gap-2" key={q.id}>
            <legend className="mb-2 whitespace-pre-wrap text-sm font-medium">{i + 1}. {q.prompt}</legend>
            {q.options.map((o) => (
              <label className="flex items-start gap-2 text-sm" key={o.id}>
                <input className="mt-1" type={q.multiple ? "checkbox" : "radio"} value={o.id} {...register(q.id)} />
                <span className="min-w-0 break-words">{o.text}</span>
              </label>
            ))}
          </fieldset>
        ))}
        <div className="flex gap-2">
          <Button disabled={formState.isSubmitting} type="submit">{formState.isSubmitting ? "Checking…" : "Finish test"}</Button>
          <Button type="button" variant="ghost" onClick={onClose}>Continue later</Button>
        </div>
      </form>
    </section>
  );
}
