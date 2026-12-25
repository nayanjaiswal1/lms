"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { createDiscussionAction } from "@/lib/discussions/actions";
import ROUTES from "@/lib/routes";

const WHOLE_COURSE = "course";

const schema = z.object({
  title: z.string().trim().min(5, "Use at least 5 characters").max(200),
  body: z.string().trim().min(1, "Describe your question").max(10000),
  tags: z.string().refine((v) => v.split(",").filter((t) => t.trim()).length <= 5, "Use up to 5 tags"),
  module_id: z.string(),
});
type Values = z.infer<typeof schema>;

interface NewDiscussionFormProps {
  slug: string;
  courseId: string;
  lessonId?: string;
  lessons: { value: string; label: string }[];
}

export function NewDiscussionForm({ slug, courseId, lessonId, lessons }: NewDiscussionFormProps) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { title: "", body: "", tags: "", module_id: lessonId ?? WHOLE_COURSE },
  });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await createDiscussionAction(slug, courseId, {
      title: v.title,
      body: v.body,
      tags: v.tags.split(",").map((t) => t.trim()).filter(Boolean),
      module_id: v.module_id === WHOLE_COURSE ? null : v.module_id,
    });
    if (result.error || !result.data) {
      toast.error(result.error ?? "Couldn't post your question.");
      return;
    }
    router.push(ROUTES.courseDiscussion(slug, result.data.id));
  });

  if (!open) {
    return <Button className="self-start" onClick={() => setOpen(true)}>Start a discussion</Button>;
  }
  return (
    <Form {...form}>
      <form className="card-base form-stack p-4" onSubmit={onSubmit}>
        <FormField control={form.control} name="title" render={({ field }) => (
          <FormItem>
            <FormLabel>Title</FormLabel>
            <FormControl><Input autoFocus {...field} /></FormControl>
            <FormMessage />
          </FormItem>
        )} />
        <FormField control={form.control} name="body" render={({ field }) => (
          <FormItem>
            <FormLabel>Question</FormLabel>
            <FormControl><Textarea rows={5} {...field} /></FormControl>
            <FormMessage />
          </FormItem>
        )} />
        <FormSelectField control={form.control} label="About" name="module_id" options={[{ value: WHOLE_COURSE, label: "The whole course" }, ...lessons]} />
        <FormField control={form.control} name="tags" render={({ field }) => (
          <FormItem>
            <FormLabel>Tags, separated by commas (optional)</FormLabel>
            <FormControl><Input {...field} /></FormControl>
            <FormMessage />
          </FormItem>
        )} />
        <div className="flex gap-2">
          <Button disabled={form.formState.isSubmitting} type="submit">Post</Button>
          <Button type="button" variant="ghost" onClick={() => setOpen(false)}>Cancel</Button>
        </div>
      </form>
    </Form>
  );
}
