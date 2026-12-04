"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { createRecipeAction } from "@/lib/labs/builder/actions";
import type { TargetPlacement } from "@/lib/labs/builder/types";
import ROUTES from "@/lib/routes";

const NewRecipeSchema = z.object({
  title: z.string().trim().min(1, "Give the lab a title").max(200),
  appVersionId: z.string().min(1, "Pick a base app"),
});
type NewRecipeValues = z.infer<typeof NewRecipeSchema>;

interface NewRecipeFormProps {
  appOptions: { label: string; value: string }[];
  placement: TargetPlacement | null;
}

export function NewRecipeForm({ appOptions, placement }: NewRecipeFormProps) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const form = useForm<NewRecipeValues>({
    resolver: zodResolver(NewRecipeSchema),
    defaultValues: { title: "", appVersionId: appOptions.length === 1 ? appOptions[0].value : "" },
  });

  const onSubmit = (values: NewRecipeValues) =>
    startTransition(async () => {
      const res = await createRecipeAction({ ...values, placement });
      if (!res.ok || !res.data) {
        toast.error(res.error ?? "Could not create the lab.");
        return;
      }
      router.push(ROUTES.labBuilderRecipe(res.data.id, "fault"));
    });

  return (
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
        <FormInputField control={form.control} label="Title" name="title" placeholder="Order list is slow in production" />
        <FormSelectField
          control={form.control}
          label="Base app"
          name="appVersionId"
          options={appOptions}
          placeholder="Choose an app"
        />
        <Button className="self-start" disabled={pending} type="submit">
          Create and pick a fault
        </Button>
      </form>
    </Form>
  );
}
