"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { createFeatureGroupAction } from "./actions";

const createGroupSchema = z.object({
  slug: z.string().trim().regex(/^[a-z][a-z0-9-]{1,31}$/, "Use 2 to 32 lowercase letters, digits or hyphens, starting with a letter."),
  name: z.string().trim().min(1, "Enter a name.").max(60, "Keep the name to 60 characters or fewer."),
  description: z.string().trim().max(200, "Keep the description to 200 characters or fewer."),
});
type CreateGroupInput = z.infer<typeof createGroupSchema>;

export function CreateGroupForm() {
  const [isPending, startTransition] = useTransition();
  const form = useForm<CreateGroupInput>({
    resolver: zodResolver(createGroupSchema),
    defaultValues: { slug: "", name: "", description: "" },
    mode: "onTouched",
  });

  function create(input: CreateGroupInput) {
    startTransition(async () => {
      const result = await createFeatureGroupAction(input);
      if (result.ok) {
        toast.success("Group created.");
        form.reset();
      } else if (result.fieldErrors?.slug) {
        form.setError("slug", { message: result.fieldErrors.slug });
      } else {
        toast.error(result.error ?? "Couldn't create the group.");
      }
    });
  }

  return (
    <Form {...form}>
      <form noValidate className="card-base form-stack p-5" onSubmit={form.handleSubmit(create)}>
        <div className="grid-responsive-2">
          <FormInputField control={form.control} label="Name" name="name" placeholder="Beta testers" />
          <FormInputField control={form.control} label="ID" name="slug" placeholder="beta" spellCheck={false} />
        </div>
        <FormInputField control={form.control} label="Description" name="description" />
        <Button className="self-start" disabled={isPending} type="submit">
          Create group
        </Button>
      </form>
    </Form>
  );
}
