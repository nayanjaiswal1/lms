"use client";

import * as React from "react";
import { Controller, type UseFieldArrayReturn, type UseFormReturn } from "react-hook-form";
import { toast } from "sonner";
import { Plus, Trash2, FolderPlus } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { CODE_LANGUAGE_OPTIONS } from "@/lib/constants";
import type { Category } from "@/lib/assessments/types";
import { createCategoryAction } from "@/app/(app)/question-bank/actions";
import { NO_CATEGORY, type QuestionFormData } from "@/app/(app)/question-bank/question-schema";

type FormType = UseFormReturn<QuestionFormData>;

export function CategoryField({ form, categories }: { form: FormType; categories: Category[] }) {
  const [adding, setAdding] = React.useState(false);
  const [name, setName] = React.useState("");

  const options = [
    { label: "Uncategorized", value: NO_CATEGORY },
    ...categories.map((c) => ({ label: c.name, value: c.id })),
  ];

  const onCreate = async () => {
    const trimmed = name.trim();
    if (!trimmed) return;
    const res = await createCategoryAction(trimmed);
    if (res.error || !res.data) {
      toast.error(res.error ?? "Could not create the category.");
      return;
    }
    form.setValue("category_id", res.data.id);
    setName("");
    setAdding(false);
  };

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-end gap-2">
        <div className="flex-1">
          <FormSelectField control={form.control} label="Category" name="category_id" options={options} />
        </div>
        <Button size="sm" type="button" variant="outline" onClick={() => setAdding((a) => !a)}>
          <FolderPlus /> New
        </Button>
      </div>
      {adding && (
        <div className="flex gap-2">
          <Input
            placeholder="e.g. Arrays & Hashing"
            ref={(el) => el?.focus()}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          <Button size="sm" type="button" onClick={onCreate}>
            Add
          </Button>
        </div>
      )}
    </div>
  );
}

export function MCQEditor({ form, options }: { form: FormType; options: UseFieldArrayReturn<QuestionFormData, "options"> }) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex items-center gap-2">
        <FormField
          control={form.control}
          name="multiple"
          render={({ field }) => (
            <FormItem className="flex flex-row items-center gap-2">
              <FormControl>
                <Checkbox checked={field.value} onCheckedChange={field.onChange} />
              </FormControl>
              <FormLabel className="font-normal">Allow multiple correct answers</FormLabel>
            </FormItem>
          )}
        />
      </div>
      <Label>Options (check the correct one)</Label>
      {options.fields.map((f, i) => (
        <div className="flex items-center gap-2" key={f.id}>
          <Controller
            control={form.control}
            name={`options.${i}.is_correct`}
            render={({ field }) => (
              <Checkbox
                aria-label="Mark correct"
                checked={field.value}
                onCheckedChange={field.onChange}
              />
            )}
          />
          <Input className="flex-1" placeholder={`Option ${i + 1}`} {...form.register(`options.${i}.text`)} />
          <Button aria-label="Remove option" size="icon" type="button" variant="ghost" onClick={() => options.remove(i)}>
            <Trash2 />
          </Button>
        </div>
      ))}
      <Button size="sm" type="button" variant="outline" onClick={() => options.append({ text: "", is_correct: false })}>
        <Plus /> Add option
      </Button>
    </div>
  );
}

export function CodingEditor({ form, cases }: { form: FormType; cases: UseFieldArrayReturn<QuestionFormData, "test_cases"> }) {
  const langs = form.watch("languages");
  const toggleLang = (value: string, on: boolean) => {
    const next = on ? [...langs, value] : langs.filter((l) => l !== value);
    form.setValue("languages", next);
  };
  return (
    <div className="flex flex-col gap-3">
      <Label>Allowed languages</Label>
      <div className="flex flex-wrap gap-3">
        {CODE_LANGUAGE_OPTIONS.map((o) => (
          <Label className="flex items-center gap-2 font-normal" key={o.value}>
            <Checkbox checked={langs.includes(o.value)} onCheckedChange={(c) => toggleLang(o.value, Boolean(c))} />
            {o.label}
          </Label>
        ))}
      </div>

      <Label>Test cases (mark some hidden)</Label>
      {cases.fields.map((f, i) => (
        <div className="card-base flex flex-col gap-2 p-3" key={f.id}>
          <div className="grid gap-2 sm:grid-cols-2">
            <Textarea className="min-h-16 font-mono text-xs" placeholder="stdin" {...form.register(`test_cases.${i}.stdin`)} />
            <Textarea className="min-h-16 font-mono text-xs" placeholder="expected output" {...form.register(`test_cases.${i}.expected`)} />
          </div>
          <div className="flex-between gap-2">
            <Label className="flex items-center gap-2 font-normal">
              <Controller
                control={form.control}
                name={`test_cases.${i}.hidden`}
                render={({ field }) => (
                  <Checkbox aria-label="Hidden test case" checked={field.value} onCheckedChange={field.onChange} />
                )}
              />
              Hidden
            </Label>
            <Input className="w-24" placeholder="weight" step="0.5" type="number" {...form.register(`test_cases.${i}.weight`)} />
            <Button aria-label="Remove case" size="icon" type="button" variant="ghost" onClick={() => cases.remove(i)}>
              <Trash2 />
            </Button>
          </div>
        </div>
      ))}
      <Button size="sm" type="button" variant="outline" onClick={() => cases.append({ stdin: "", expected: "", hidden: false, weight: "1" })}>
        <Plus /> Add test case
      </Button>
    </div>
  );
}

export function BlanksEditor({ form, blanks }: { form: FormType; blanks: UseFieldArrayReturn<QuestionFormData, "blanks"> }) {
  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-muted-foreground">
        Write ___ in the prompt for each blank, then give its accepted answers in the same order. Separate alternatives with |.
      </p>
      {blanks.fields.map((f, i) => (
        <div className="card-base flex flex-col gap-2 p-3" key={f.id}>
          <Label htmlFor={`blank-${f.id}`}>Blank {i + 1}</Label>
          <Input className="font-mono" id={`blank-${f.id}`} placeholder="git add | git stage" {...form.register(`blanks.${i}.answers`)} />
          <div className="flex-between flex-wrap gap-2">
            <Label className="flex items-center gap-2 font-normal">
              <Controller
                control={form.control}
                name={`blanks.${i}.case_sensitive`}
                render={({ field }) => <Checkbox checked={field.value} onCheckedChange={field.onChange} />}
              />
              Match upper and lower case
            </Label>
            <Input
              aria-label={`Number tolerance for blank ${i + 1}`}
              className="w-40"
              min="0"
              placeholder="± tolerance"
              step="any"
              type="number"
              {...form.register(`blanks.${i}.tolerance`)}
            />
            <Button aria-label={`Remove blank ${i + 1}`} size="icon" type="button" variant="ghost" onClick={() => blanks.remove(i)}>
              <Trash2 />
            </Button>
          </div>
        </div>
      ))}
      <Button
        size="sm"
        type="button"
        variant="outline"
        onClick={() => blanks.append({ answers: "", case_sensitive: false, tolerance: "" })}
      >
        <Plus /> Add blank
      </Button>
    </div>
  );
}

export function CodeOrderEditor({ form }: { form: FormType }) {
  return (
    <FormField
      control={form.control}
      name="code"
      render={({ field }) => (
        <FormItem>
          <FormLabel>Code in the correct order</FormLabel>
          <FormControl>
            <Textarea className="min-h-40 font-mono text-xs" placeholder="One line per block. Learners see the lines shuffled." {...field} />
          </FormControl>
          <FormMessage />
        </FormItem>
      )}
    />
  );
}
