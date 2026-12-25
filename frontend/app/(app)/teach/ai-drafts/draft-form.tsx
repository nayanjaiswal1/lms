"use client";

import { useRouter } from "next/navigation";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { createDraftAction } from "@/lib/ai-drafts/actions";
import { KIND_LABELS, type DraftKind } from "@/lib/ai-drafts/types";
import ROUTES from "@/lib/routes";

const schema = z.object({
  kind: z.enum(["questions", "coding", "outline", "lab"]),
  topic: z.string().trim().min(1, "Describe what you need").max(1000),
  difficulty: z.enum(["beginner", "intermediate", "advanced", "expert"]),
  language: z.string(),
  count: z.coerce.number().int().min(1).max(20),
});
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

const DIFFICULTIES = [
  { value: "beginner", label: "Beginner" },
  { value: "intermediate", label: "Intermediate" },
  { value: "advanced", label: "Advanced" },
  { value: "expert", label: "Expert" },
];

const LANGUAGES = [
  { value: "python", label: "Python" },
  { value: "javascript", label: "JavaScript" },
  { value: "typescript", label: "TypeScript" },
  { value: "go", label: "Go" },
  { value: "java", label: "Java" },
  { value: "cpp", label: "C++" },
  { value: "c", label: "C" },
  { value: "rust", label: "Rust" },
  { value: "ruby", label: "Ruby" },
  { value: "csharp", label: "C#" },
];

interface DraftFormProps {
  kinds: DraftKind[];
  lesson: { id: string; title: string } | null;
}

export function DraftForm({ kinds, lesson }: DraftFormProps) {
  const router = useRouter();
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(schema),
    defaultValues: { kind: kinds[0], topic: lesson ? `Key ideas of "${lesson.title}"` : "", difficulty: "intermediate", language: "python", count: 5 },
  });
  const kind = useWatch({ control: form.control, name: "kind" });
  const busy = form.formState.isSubmitting;

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await createDraftAction({ ...v, module_id: lesson?.id ?? "" });
    if (result.error || !result.data) {
      toast.error(result.error ?? "Couldn't write the draft.");
      return;
    }
    router.push(ROUTES.aiDraft(result.data.id));
  });

  return (
    <Form {...form}>
      <form noValidate aria-busy={busy} className="card-base form-stack p-5" onSubmit={onSubmit}>
        {lesson && <p className="text-sm text-muted-foreground">Uses the text of the lesson “{lesson.title}”.</p>}
        <div className="grid gap-4 sm:grid-cols-3">
          <FormSelectField control={form.control} label="What to draft" name="kind" options={kinds.map((k) => ({ value: k, label: KIND_LABELS[k] }))} />
          <FormSelectField control={form.control} label="Difficulty" name="difficulty" options={DIFFICULTIES} />
          {kind === "coding" && <FormSelectField control={form.control} label="Language" name="language" options={LANGUAGES} />}
          {(kind === "questions" || kind === "outline") && (
            <FormInputField control={form.control} label={kind === "questions" ? "Questions" : "Sections"} max={20} min={1} name="count" type="number" />
          )}
        </div>
        <FormTextareaField control={form.control} description="Say who it is for and what they should be able to do." label="Topic" name="topic" rows={3} />
        <Button className="self-start" disabled={busy} type="submit">{busy ? "Writing the draft…" : "Write draft"}</Button>
      </form>
    </Form>
  );
}
