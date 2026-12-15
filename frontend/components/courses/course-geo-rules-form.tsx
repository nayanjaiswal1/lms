"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { saveCourseGeoRulesAction } from "@/lib/courses/actions";
import { geoRulesSchema, toCodes, type GeoRulesInput } from "@/lib/courses/geo-rules";
import type { CourseGeoRules } from "@/lib/server/courses";

interface CourseGeoRulesFormProps {
  courseId: string;
  initial: CourseGeoRules;
}

export function CourseGeoRulesForm({ courseId, initial }: CourseGeoRulesFormProps) {
  const [pending, startTransition] = useTransition();
  const form = useForm<GeoRulesInput>({
    resolver: zodResolver(geoRulesSchema),
    defaultValues: { allowed: initial.allowed.join(", "), blocked: initial.blocked.join(", ") },
  });

  const onSubmit = form.handleSubmit((values) => {
    startTransition(async () => {
      const result = await saveCourseGeoRulesAction(courseId, {
        allowed: toCodes(values.allowed),
        blocked: toCodes(values.blocked),
      });
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Could not save the country rules.");
        return;
      }
      form.reset({ allowed: result.data.allowed.join(", "), blocked: result.data.blocked.join(", ") });
      toast.success("Country rules saved.");
    });
  });

  return (
    <section aria-labelledby="geo-rules-heading" className="card-base mt-8 p-5">
      <h2 className="section-title" id="geo-rules-heading">Country availability</h2>
      <p className="mb-4 text-sm text-muted-foreground">
        Leave both empty to offer the course everywhere. Learners already enrolled keep access, and course staff are never blocked.
      </p>
      <Form {...form}>
        <form noValidate className="form-stack" onSubmit={onSubmit}>
          <FormInputField
            control={form.control}
            description="Only learners in these countries can enroll, buy or open preview lessons."
            disabled={pending}
            label="Allowed countries"
            name="allowed"
            placeholder="IN, US"
          />
          <FormInputField
            control={form.control}
            description="Learners in these countries are refused."
            disabled={pending}
            label="Blocked countries"
            name="blocked"
            placeholder="Two-letter codes, comma separated"
          />
          <Button className="w-fit" disabled={pending || !form.formState.isDirty} type="submit">
            {pending ? "Saving…" : "Save country rules"}
          </Button>
        </form>
      </Form>
    </section>
  );
}
