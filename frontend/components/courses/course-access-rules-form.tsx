"use client";

import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { saveAccessRulesAction } from "@/lib/courses/actions";
import type { CourseAccessRules, CourseSection } from "@/lib/server/courses";

interface CourseAccessRulesFormProps {
  courseId: string;
  initial: CourseAccessRules;
  sections: CourseSection[];
  courses: { id: string; title: string }[];
}

interface Values {
  prerequisites: string[];
  modules: { days: string; requires: string }[];
}

export function CourseAccessRulesForm({ courseId, initial, sections, courses }: CourseAccessRulesFormProps) {
  const lessons = sections.flatMap((s) => s.modules.map((m) => ({ id: m.id, title: m.title, section: s.title })));

  function toValues(rules: CourseAccessRules): Values {
    const byModule = new Map(rules.modules.map((m) => [m.module_id, m]));
    return {
      prerequisites: rules.prerequisites.map((c) => c.id),
      modules: lessons.map((l) => ({
        days: byModule.get(l.id)?.unlock_after_days?.toString() ?? "",
        requires: byModule.get(l.id)?.requires_module_id ?? "",
      })),
    };
  }

  const { register, handleSubmit, reset, formState } = useForm<Values>({ defaultValues: toValues(initial) });

  const onSubmit = handleSubmit(async (v) => {
    const result = await saveAccessRulesAction(courseId, {
      prerequisites: v.prerequisites,
      modules: lessons
        .map((l, i) => ({
          module_id: l.id,
          unlock_after_days: v.modules[i].days ? Number(v.modules[i].days) : null,
          requires_module_id: v.modules[i].requires || null,
        }))
        .filter((m) => m.unlock_after_days !== null || m.requires_module_id !== null),
    });
    if (!result.ok || !result.data) {
      toast.error(result.error ?? "Could not save the access rules.");
      return;
    }
    reset(toValues(result.data));
    toast.success("Access rules saved.");
  });

  return (
    <section aria-labelledby="access-heading" className="card-base mt-8 p-5">
      <h2 className="section-title" id="access-heading">Prerequisites and schedule</h2>
      <p className="mb-4 text-sm text-muted-foreground">
        Learners can enroll at any time, but lessons stay locked until these rules are met. Free previews and course staff are never locked.
      </p>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        {courses.length > 0 && (
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 text-sm font-medium">Courses to finish first</legend>
            <div className="flex max-h-48 flex-col gap-2 overflow-y-auto">
              {courses.map((c) => (
                <label className="flex items-center gap-2 text-sm" key={c.id}>
                  <input type="checkbox" value={c.id} {...register("prerequisites")} />
                  {c.title}
                </label>
              ))}
            </div>
          </fieldset>
        )}
        <details>
          <summary className="cursor-pointer text-sm font-medium">Lesson schedule ({lessons.length} lessons)</summary>
          <ul className="mt-3 flex flex-col divide-y divide-border">
            {lessons.map((l, i) => (
              <li className="grid gap-2 py-3 sm:grid-cols-3 sm:items-end" key={l.id}>
                <p className="min-w-0 break-words text-sm">
                  <span className="font-medium">{l.title}</span>
                  <span className="block text-xs text-muted-foreground">{l.section}</span>
                </p>
                <label className="flex flex-col gap-1 text-xs text-muted-foreground" htmlFor={`access-days-${l.id}`}>
                  Days after joining
                  <Input id={`access-days-${l.id}`} inputMode="numeric" max={1095} min={1} type="number" {...register(`modules.${i}.days`)} />
                </label>
                <label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
                  After lesson
                  <select className="h-9 w-full rounded-md border border-input bg-background px-2 text-sm text-foreground" disabled={i === 0} {...register(`modules.${i}.requires`)}>
                    <option value="">None</option>
                    {lessons.slice(0, i).map((earlier) => <option key={earlier.id} value={earlier.id}>{earlier.title}</option>)}
                  </select>
                </label>
              </li>
            ))}
          </ul>
        </details>
        <Button className="w-fit" disabled={formState.isSubmitting || !formState.isDirty} type="submit">
          {formState.isSubmitting ? "Saving…" : "Save access rules"}
        </Button>
      </form>
    </section>
  );
}
