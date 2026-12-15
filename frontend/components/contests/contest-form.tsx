"use client";

import { useRouter } from "next/navigation";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Trash2 } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { ContestProblemPicker } from "@/components/contests/contest-problem-picker";
import { createContestAction, updateContestAction } from "@/lib/contests/actions";
import { CONTEST_SCORING_OPTIONS, problemLetter, type Contest } from "@/lib/contests/types";
import ROUTES from "@/lib/routes";

const MAX_PROBLEMS = 26;

const Schema = z
  .object({
    title: z.string().trim().min(1, "Give the contest a title").max(200),
    description: z.string().trim().max(5000),
    starts_at: z.string().min(1, "Pick a start time"),
    ends_at: z.string().min(1, "Pick an end time"),
    scoring: z.enum(["icpc", "points"]),
    freeze_minutes: z.coerce.number().int().min(0),
    late_join: z.boolean(),
    problems: z
      .array(z.object({ problem_id: z.string(), title: z.string(), points: z.coerce.number().int().min(1).max(10000) }))
      .min(1, "Add at least one problem")
      .max(MAX_PROBLEMS, `At most ${MAX_PROBLEMS} problems`),
  })
  .refine((v) => new Date(v.starts_at).getTime() > Date.now(), { message: "Start in the future", path: ["starts_at"] })
  .refine((v) => new Date(v.ends_at).getTime() > new Date(v.starts_at).getTime(), { message: "End after the start", path: ["ends_at"] })
  .refine(
    (v) => v.freeze_minutes * 60_000 < new Date(v.ends_at).getTime() - new Date(v.starts_at).getTime(),
    { message: "The freeze must be shorter than the contest", path: ["freeze_minutes"] },
  );
type FormInput = z.input<typeof Schema>;
type FormData = z.output<typeof Schema>;

function toLocalInput(iso: string): string {
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

interface ContestFormProps {
  contest: Contest | null;
}

export function ContestForm({ contest }: ContestFormProps) {
  const router = useRouter();
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(Schema),
    defaultValues: {
      title: contest?.title ?? "",
      description: contest?.description ?? "",
      starts_at: contest ? toLocalInput(contest.starts_at) : "",
      ends_at: contest ? toLocalInput(contest.ends_at) : "",
      scoring: contest?.scoring ?? "icpc",
      freeze_minutes: contest?.freeze_minutes ?? 0,
      late_join: contest?.late_join ?? false,
      problems: (contest?.problems ?? []).map((p) => ({ problem_id: p.id, title: p.title ?? "", points: p.points })),
    },
  });
  const scoring = useWatch({ control: form.control, name: "scoring" });
  const problems = useFieldArray({ control: form.control, name: "problems" });
  const chosen = new Set(problems.fields.map((f) => f.problem_id));

  const onSubmit = async (data: FormData) => {
    const input = {
      title: data.title,
      description: data.description,
      starts_at: new Date(data.starts_at).toISOString(),
      ends_at: new Date(data.ends_at).toISOString(),
      scoring: data.scoring,
      freeze_minutes: data.freeze_minutes,
      late_join: data.late_join,
      problems: data.problems.map((p) => ({ problem_id: p.problem_id, points: p.points })),
    };
    const res = contest ? await updateContestAction(contest.id, input) : await createContestAction(input);
    if (!res.ok || !res.data) {
      toast.error(res.error ?? "Couldn't save the contest.");
      return;
    }
    toast.success(contest ? "Contest saved." : "Contest created as a draft. Publish it when it is ready.");
    router.push(ROUTES.contest(res.data.id));
  };

  return (
    <Form {...form}>
      <form className="card-base form-stack p-5" onSubmit={form.handleSubmit(onSubmit)}>
        <FormInputField control={form.control} label="Title" maxLength={200} name="title" />
        <FormTextareaField control={form.control} label="Description and rules" maxLength={5000} name="description" rows={4} />
        <div className="grid-responsive-2">
          <FormInputField control={form.control} label="Starts" name="starts_at" type="datetime-local" />
          <FormInputField control={form.control} label="Ends" name="ends_at" type="datetime-local" />
        </div>
        <div className="grid-responsive-2">
          <FormSelectField
            control={form.control}
            description={CONTEST_SCORING_OPTIONS.find((o) => o.value === scoring)?.description}
            label="Scoring"
            name="scoring"
            options={CONTEST_SCORING_OPTIONS}
          />
          <FormInputField
            control={form.control}
            description="Learners stop seeing scoreboard changes this many minutes before the end. 0 means no freeze."
            inputMode="numeric"
            label="Scoreboard freeze (minutes)"
            name="freeze_minutes"
          />
        </div>
        <FormSwitchField
          control={form.control}
          description="Let learners register after the start. Their time still counts from the contest start."
          label="Allow late join"
          name="late_join"
        />
        <fieldset className="stack-sm">
          <legend className="text-sm font-medium text-foreground">Problems</legend>
          {problems.fields.map((field, i) => (
            <div className="flex items-start gap-2" key={field.id}>
              <span className="mt-8 w-6 shrink-0 text-sm font-semibold text-muted-foreground">{problemLetter(i)}</span>
              <p className="mt-8 min-w-0 flex-1 truncate text-sm">{field.title || "Problem"}</p>
              <div className="w-28 shrink-0">
                <FormInputField control={form.control} inputMode="numeric" label="Points" name={`problems.${i}.points`} />
              </div>
              <Button
                aria-label={`Remove ${field.title || "problem"}`}
                className="mt-7"
                size="icon"
                type="button"
                variant="ghost"
                onClick={() => problems.remove(i)}
              >
                <Trash2 aria-hidden className="size-4" />
              </Button>
            </div>
          ))}
          {form.formState.errors.problems?.message && (
            <p className="text-sm text-destructive">{form.formState.errors.problems.message}</p>
          )}
          {problems.fields.length < MAX_PROBLEMS && (
            <ContestProblemPicker
              chosenIds={chosen}
              onAdd={(p) => problems.append({ problem_id: p.id, title: p.title, points: 100 })}
            />
          )}
        </fieldset>
        <div>
          <Button disabled={form.formState.isSubmitting} type="submit">
            {form.formState.isSubmitting ? "Saving…" : contest ? "Save contest" : "Create draft"}
          </Button>
        </div>
      </form>
    </Form>
  );
}
