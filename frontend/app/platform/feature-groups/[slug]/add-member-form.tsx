"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { addGroupMemberAction } from "../actions";

const addMemberSchema = z.object({ email: z.string().trim().email("Enter the person's email address.") });
type AddMemberInput = z.infer<typeof addMemberSchema>;

export function AddMemberForm({ slug }: { slug: string }) {
  const [isPending, startTransition] = useTransition();
  const form = useForm<AddMemberInput>({ resolver: zodResolver(addMemberSchema), defaultValues: { email: "" }, mode: "onTouched" });

  function add({ email }: AddMemberInput) {
    startTransition(async () => {
      const result = await addGroupMemberAction(slug, email);
      if (result.ok) {
        toast.success("Added to the group.");
        form.reset();
      } else if (result.fieldErrors?.email) {
        form.setError("email", { message: result.fieldErrors.email });
      } else {
        toast.error(result.error ?? "Couldn't add this person.");
      }
    });
  }

  return (
    <Form {...form}>
      <form noValidate className="card-base flex flex-col gap-3 p-5 sm:flex-row sm:items-end" onSubmit={form.handleSubmit(add)}>
        <div className="min-w-0 flex-1">
          <FormInputField
            control={form.control}
            description="The account must already exist and have a verified email."
            label="Email"
            name="email"
            placeholder="name@example.com"
            spellCheck={false}
            type="email"
          />
        </div>
        <Button disabled={isPending} type="submit">
          Add member
        </Button>
      </form>
    </Form>
  );
}
