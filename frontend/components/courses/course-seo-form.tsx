"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { saveCourseSEOAction } from "@/lib/courses/actions";
import type { CourseSEO } from "@/lib/server/courses";

const words = (value: string) => value.split(",").map((k) => k.trim()).filter(Boolean);

const schema = z.object({
  title: z.string().trim().max(60, "Use up to 60 characters"),
  description: z.string().trim().max(160, "Use up to 160 characters"),
  keywords: z.string().refine((v) => words(v).length <= 10, "Use up to 10 keywords"),
});
type Values = z.infer<typeof schema>;

const toValues = (seo: CourseSEO): Values => ({
  title: seo.meta_title,
  description: seo.meta_description,
  keywords: seo.meta_keywords.join(", "),
});

export function CourseSEOForm({ courseId, initial }: { courseId: string; initial: CourseSEO }) {
  const form = useForm<Values>({ resolver: zodResolver(schema), defaultValues: toValues(initial) });
  const { isSubmitting, isDirty } = form.formState;

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await saveCourseSEOAction(courseId, {
      meta_title: v.title,
      meta_description: v.description,
      meta_keywords: words(v.keywords),
    });
    if (!result.ok || !result.data) {
      toast.error(result.error ?? "Could not save the search settings.");
      return;
    }
    form.reset(toValues(result.data));
    toast.success("Search settings saved.");
  });

  return (
    <section aria-labelledby="seo-heading" className="card-base mt-8 p-5">
      <h2 className="section-title" id="seo-heading">Search engines</h2>
      <p className="mb-4 text-sm text-muted-foreground">How this course shows up in search results and shared links. Leave a field empty to use the course title and description.</p>
      <Form {...form}>
        <form noValidate className="form-stack" onSubmit={onSubmit}>
          <FormInputField control={form.control} description="Up to 60 characters." label="Title" name="title" />
          <FormInputField control={form.control} description="Up to 160 characters." label="Description" name="description" />
          <FormInputField control={form.control} description="Up to 10, separated by commas." label="Keywords" name="keywords" />
          <Button className="w-fit" disabled={isSubmitting || !isDirty} type="submit">{isSubmitting ? "Saving…" : "Save search settings"}</Button>
        </form>
      </Form>
    </section>
  );
}
