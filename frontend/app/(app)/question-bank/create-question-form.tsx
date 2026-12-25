"use client";

import { useForm, useFieldArray, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import {
  QUESTION_TYPE,
  QUESTION_TYPE_OPTIONS,
  ASSESSMENT_DIFFICULTY_OPTIONS,
} from "@/lib/constants";
import type { Category } from "@/lib/assessments/types";
import { createQuestionAction } from "@/app/(app)/question-bank/actions";
import { NO_CATEGORY, QuestionSchema, type QuestionFormData } from "@/app/(app)/question-bank/question-schema";
import {
  BlanksEditor,
  CategoryField,
  CodeOrderEditor,
  CodingEditor,
  MCQEditor,
} from "@/app/(app)/question-bank/question-editors";

interface CreateQuestionFormProps {
  categories: Category[];
  onCreated: () => void;
}

export function CreateQuestionForm({ categories, onCreated }: CreateQuestionFormProps) {
  const form = useForm<QuestionFormData>({
    resolver: zodResolver(QuestionSchema),
    defaultValues: {
      type: "mcq",
      title: "",
      difficulty: "intermediate",
      default_points: "1",
      tags: "",
      category_id: NO_CATEGORY,
      prompt: "",
      multiple: false,
      explanation: "",
      options: [
        { text: "", is_correct: true },
        { text: "", is_correct: false },
      ],
      blanks: [{ answers: "", case_sensitive: false, tolerance: "" }],
      code: "",
      languages: ["python"],
      test_cases: [{ stdin: "", expected: "", hidden: false, weight: "1" }],
    },
  });
  const options = useFieldArray({ control: form.control, name: "options" });
  const blanks = useFieldArray({ control: form.control, name: "blanks" });
  const cases = useFieldArray({ control: form.control, name: "test_cases" });
  const type = useWatch({ control: form.control, name: "type" });

  const onSubmit = async (data: QuestionFormData) => {
    const res = await createQuestionAction({
      type: data.type,
      title: data.title,
      difficulty: data.difficulty,
      default_points: Number(data.default_points),
      tags: data.tags.split(",").map((t) => t.trim()).filter(Boolean),
      category_id: data.category_id === NO_CATEGORY ? null : data.category_id,
      prompt: data.prompt,
      multiple: data.multiple,
      options: data.options,
      explanation: data.explanation,
      languages: data.languages,
      blanks: data.blanks.map((b) => ({
        answers: b.answers.split("|").map((a) => a.trim()).filter(Boolean),
        case_sensitive: b.case_sensitive,
        ...(b.tolerance.trim() === "" ? {} : { tolerance: Number(b.tolerance) }),
      })),
      blocks: data.code.split("\n").filter((line) => line.trim() !== "").map((text) => ({ text })),
      test_cases: data.test_cases.map((c) => ({ ...c, weight: Number(c.weight) })),
    });
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Question created.");
    form.reset();
    onCreated();
  };

  return (
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
        <FormField
          control={form.control}
          name="type"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Question type</FormLabel>
              <Select value={field.value} onValueChange={field.onChange}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  {QUESTION_TYPE_OPTIONS.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormInputField control={form.control} label="Title" name="title" placeholder="e.g. Two Sum" />

        <div className="grid gap-4 sm:grid-cols-3">
          <FormField
            control={form.control}
            name="difficulty"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Difficulty</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {ASSESSMENT_DIFFICULTY_OPTIONS.map((o) => (
                      <SelectItem key={o.value} value={o.value}>
                        {o.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormInputField control={form.control} label="Points" name="default_points" type="number" />
          <FormInputField control={form.control} label="Tags (comma sep)" name="tags" placeholder="arrays, hashing" />
        </div>

        <CategoryField categories={categories} form={form} />

        <FormField
          control={form.control}
          name="prompt"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Prompt</FormLabel>
              <FormControl>
                <Textarea placeholder="Describe the question…" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        {type === QUESTION_TYPE.MCQ && <MCQEditor form={form} options={options} />}
        {type === QUESTION_TYPE.CODING && <CodingEditor cases={cases} form={form} />}
        {type === QUESTION_TYPE.FILL_BLANK && <BlanksEditor blanks={blanks} form={form} />}
        {type === QUESTION_TYPE.CODE_ORDER && <CodeOrderEditor form={form} />}

        <Button disabled={form.formState.isSubmitting} type="submit">
          {form.formState.isSubmitting ? "Saving…" : "Create question"}
        </Button>
      </form>
    </Form>
  );
}
