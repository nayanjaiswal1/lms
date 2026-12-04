"use client";

import { useRouter } from "next/navigation";
import { useWatch, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { FormCheckboxField } from "@/components/ui/form-checkbox-field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { MemberProgress, TestTemplate } from "@/lib/server/groups";
import type { Terminology } from "@/lib/terminology";
import { createTestTemplateAction, enterOfflineTestScoresAction } from "@/app/(app)/groups/actions";
import ROUTES from "@/lib/routes";

// Sentinel for "create a new test" — kept distinct from "" so an empty
// template_id form value unambiguously means "no template picked yet" while
// this value drives the Select's own placeholder state.
const CREATE_NEW_VALUE = "__create_new__";

const Schema = z.object({
  test_name: z.string().min(1, "Test name is required.").max(200),
  test_date: z.string().min(1, "Date is required."),
  max_score: z.coerce.number().positive("Max score must be greater than 0."),
  template_id: z.string().optional(),
  save_as_template: z.boolean().default(false),
  scores: z.array(
    z.object({
      user_id: z.string(),
      name: z.string(),
      score: z.coerce.number().min(0, "Score can't be negative."),
    }),
  ),
});
type FormInput = z.input<typeof Schema>;
type FormData = z.output<typeof Schema>;

// Outside the component so the render stays pure (react-hooks/purity).
function todayIsoDate(): string {
  return new Date().toISOString().slice(0, 10);
}

interface EnterScoresFormProps {
  groupId: string;
  roster: MemberProgress[];
  templates: TestTemplate[];
  t: Terminology;
}

export function EnterScoresForm({ groupId, roster, templates, t }: EnterScoresFormProps) {
  const router = useRouter();
  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(Schema),
    defaultValues: {
      test_name: "",
      test_date: todayIsoDate(),
      max_score: 100,
      template_id: "",
      save_as_template: false,
      scores: roster.map((s) => ({ user_id: s.user_id, name: s.name, score: 0 })),
    },
  });
  const templateId = useWatch({ control: form.control, name: "template_id" });

  const handleTemplateChange = (value: string) => {
    if (value === CREATE_NEW_VALUE) {
      form.setValue("template_id", "");
      return;
    }
    form.setValue("template_id", value);
    const template = templates.find((tt) => tt.id === value);
    if (template) {
      form.setValue("test_name", template.name);
      form.setValue("max_score", template.max_score);
    }
  };

  const onSubmit = async (data: FormData) => {    let templateId = data.template_id || undefined;
    if (!templateId && data.save_as_template) {
      const templateRes = await createTestTemplateAction({ name: data.test_name, max_score: data.max_score });
      if (templateRes.error) {
        toast.error(templateRes.error);
        return;
      }
      templateId = templateRes.data?.id;
    }

    const res = await enterOfflineTestScoresAction(groupId, {
      test_name: data.test_name,
      test_date: data.test_date,
      max_score: data.max_score,
      scores: data.scores.map((s) => ({ user_id: s.user_id, score: s.score })),
      template_id: templateId,
    });
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Scores saved.");
    router.push(`${ROUTES.group(groupId)}/tests`);
  };

  if (roster.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Add {t.studentPlural.toLowerCase()} to this {t.class_.toLowerCase()} before entering test scores.
      </p>
    );
  }

  return (
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
        <div className="stack-sm">
          {templates.length > 0 && (
            <FormItem>
              <FormLabel>Use existing template</FormLabel>
              <Select defaultValue={CREATE_NEW_VALUE} onValueChange={handleTemplateChange}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="Create new" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value={CREATE_NEW_VALUE}>Create new</SelectItem>
                  {templates.map((template) => (
                    <SelectItem key={template.id} value={template.id}>
                      {template.name} (max {template.max_score})
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FormItem>
          )}
          <FormInputField control={form.control} label="Test name" name="test_name" placeholder="Unit Test 1 — Measurement" />
          <FormField
            control={form.control}
            name="test_date"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Date</FormLabel>
                <FormControl>
                  <Input type="date" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormInputField control={form.control} label="Max score" min={1} name="max_score" step="0.5" type="number" />
          {!templateId && (
            <FormCheckboxField
              control={form.control}
              label="Save this test name and max score as a reusable template"
              name="save_as_template"
            />
          )}
        </div>

        <div className="card-base p-4">
          <h3 className="text-sm font-medium text-foreground mb-3">Scores</h3>
          <div className="flex flex-col divide-y divide-border">
            {roster.map((s, i) => (
              <div className="flex-between gap-4 py-2" key={s.user_id}>
                <div className="flex flex-col min-w-0">
                  <span className="truncate font-medium">{s.name}</span>
                  <span className="truncate text-xs text-muted-foreground">{s.email}</span>
                </div>
                <div className="w-24 flex-shrink-0">
                  <FormInputField
                    control={form.control}
                    label="Score"
                    min={0}
                    name={`scores.${i}.score`}
                    step="0.5"
                    type="number"
                  />
                </div>
              </div>
            ))}
          </div>
        </div>

        <Button className="self-start" disabled={form.formState.isSubmitting} type="submit">
          {form.formState.isSubmitting ? "Saving…" : "Save scores"}
        </Button>
      </form>
    </Form>
  );
}
