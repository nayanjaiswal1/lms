"use client";

import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { applyAction } from "@/lib/cohort/actions";
import type { FormQuestion } from "@/lib/cohort/types";
import ROUTES from "@/lib/routes";

interface ApplyFormProps {
  groupId: string;
  questions: FormQuestion[];
}

interface Values {
  motivation: string;
  answers: Record<string, string>;
}

export function ApplyForm({ groupId, questions }: ApplyFormProps) {
  const router = useRouter();
  const { register, handleSubmit, formState } = useForm<Values>({ defaultValues: { motivation: "", answers: {} } });
  const { errors, isSubmitting } = formState;

  const onSubmit = handleSubmit(async (v) => {
    const answers = Object.fromEntries(Object.entries(v.answers).filter(([, a]) => a));
    const result = await applyAction(groupId, { motivation: v.motivation, answers });
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Application sent.");
    router.push(ROUTES.ADMISSIONS);
  });

  return (
    <form noValidate className="flex flex-col gap-6" onSubmit={onSubmit}>
      <div className="flex flex-col gap-2">
        <label className="font-medium" htmlFor="motivation">Why do you want to join?</label>
        <Textarea
          aria-describedby={errors.motivation ? "motivation-error" : undefined}
          aria-invalid={Boolean(errors.motivation)}
          id="motivation"
          rows={6}
          {...register("motivation", { validate: (v) => (v.trim().length >= 50 && v.trim().length <= 5000) || "Write 50 to 5000 characters" })}
        />
        {errors.motivation && <p className="text-sm text-destructive" id="motivation-error">{errors.motivation.message}</p>}
      </div>
      {questions.map((q) => {
        const name = `answers.${q.id}` as const;
        const rules = { required: q.required && "Answer this question" };
        const error = errors.answers?.[q.id];
        return (
          <fieldset className="flex flex-col gap-2" key={q.id}>
            <legend className="mb-2 font-medium">{q.prompt}{q.required ? "" : " (optional)"}</legend>
            {q.type === "mcq" ? (
              (q.options ?? []).map((o) => (
                <label className="flex items-start gap-2 text-sm" key={o}>
                  <input className="mt-1" type="radio" value={o} {...register(name, rules)} />
                  {o}
                </label>
              ))
            ) : (
              <Textarea aria-label={q.prompt} rows={4} {...register(name, rules)} />
            )}
            {error && <p className="text-sm text-destructive" role="alert">{error.message}</p>}
          </fieldset>
        );
      })}
      <Button className="w-fit" disabled={isSubmitting} type="submit">{isSubmitting ? "Sending…" : "Send application"}</Button>
    </form>
  );
}
