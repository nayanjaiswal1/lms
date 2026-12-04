"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Plus } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { FormSelectField } from "@/components/ui/form-select-field";
import { FormTextareaField } from "@/components/ui/form-textarea-field";
import { MAX_BODY, MAX_TITLE, SECTION_KINDS } from "@/lib/learning/notebook";
import { addSectionAction } from "@/app/(app)/learning/subjects/actions";

const Schema = z.object({
  kind: z.string().min(1),
  title: z.string().trim().min(1, "Required").max(MAX_TITLE, `Up to ${MAX_TITLE} characters`),
  body: z.string().trim().min(1, "Required").max(MAX_BODY, `Up to ${MAX_BODY} characters`),
});
type FormData = z.infer<typeof Schema>;

const DEFAULTS: FormData = { kind: SECTION_KINDS[0].value, title: "", body: "" };
const KIND_OPTIONS = SECTION_KINDS.map((k) => ({ value: k.value, label: k.label }));

/** Adds one block to the concept; a block that repeats an existing one is refused by the server. */
export function AddSection({ concept }: { concept: string }) {
  const form = useForm<FormData>({ resolver: zodResolver(Schema), defaultValues: DEFAULTS });
  async function onSubmit(data: FormData) {
    const result = await addSectionAction(concept, data);
    if (!result.ok) return toast.error(result.error ?? "Couldn't add the block.");
    form.reset(DEFAULTS);
  }
  return (
    <Form {...form}>
      <form className="card-base form-stack p-4" onSubmit={form.handleSubmit(onSubmit)}>
        <FormSelectField control={form.control} label="Kind" name="kind" options={KIND_OPTIONS} />
        <FormInputField control={form.control} label="Title" name="title" />
        <FormTextareaField control={form.control} label="Text" name="body" rows={4} />
        <Button className="self-start" disabled={form.formState.isSubmitting} type="submit">
          <Plus aria-hidden /> Add block
        </Button>
      </form>
    </Form>
  );
}
