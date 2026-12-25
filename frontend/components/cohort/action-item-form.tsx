"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { addActionItemAction } from "@/lib/cohort/actions";

const schema = z.object({
  description: z.string().trim().min(1, "Write what needs to be done").max(500),
  owner_id: z.string().min(1, "Choose who does this"),
  due_on: z.string(),
});

interface ActionItemFormProps {
  sessionId: string;
  people: { value: string; label: string }[];
}

export function ActionItemForm({ sessionId, people }: ActionItemFormProps) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { description: "", owner_id: people[0]?.value ?? "", due_on: "" } });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await addActionItemAction(sessionId, v);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    form.reset({ ...v, description: "" });
  });

  return (
    <Form {...form}>
      <form noValidate className="grid items-end gap-3 sm:grid-cols-[1fr_12rem_10rem_auto]" onSubmit={onSubmit}>
        <FormInputField control={form.control} label="New action item" name="description" />
        <FormSelectField control={form.control} label="Who" name="owner_id" options={people} />
        <FormInputField control={form.control} label="Due (optional)" name="due_on" type="date" />
        <Button disabled={form.formState.isSubmitting} type="submit">Add</Button>
      </form>
    </Form>
  );
}
