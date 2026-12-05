"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Sparkles } from "lucide-react";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import ROUTES from "@/lib/routes";
import { createJournalEntryAction, updateJournalEntryAction } from "@/app/(app)/journal/actions";
import {
  MIN_STRUCTURE_LENGTH,
  useJournalStructure,
} from "@/components/journal/use-journal-structure";
import type { DuplicateHit, JournalCategoryNode, JournalEntry } from "@/lib/server/entries";

const Schema = z.object({
  entry_date: z.string().optional(),
  category: z.string().trim().min(1, "Required").max(60, "Must not exceed 60 characters"),
  subcategory: z.string().trim().min(1, "Required").max(60, "Must not exceed 60 characters"),
  title: z.string().trim().min(1, "Required").max(200, "Must not exceed 200 characters"),
  content: z.string().trim().min(1, "Required").max(20000, "Must not exceed 20,000 characters"),
});
type FormValues = z.infer<typeof Schema>;

function todayLocalISODate(): string {
  const d = new Date();
  const month = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${d.getFullYear()}-${month}-${day}`;
}

interface JournalEntryFormProps {
  entry?: JournalEntry;
  categories: JournalCategoryNode[];
  draft?: Partial<Pick<FormValues, "category" | "subcategory" | "title" | "content">>;
  onSaved?: () => void;
  contentAutoFocus?: boolean;
}

export function JournalEntryForm({
  entry,
  categories,
  draft,
  onSaved,
  contentAutoFocus,
}: JournalEntryFormProps) {
  const router = useRouter();
  const form = useForm<FormValues>({
    resolver: zodResolver(Schema),
    defaultValues: {
      entry_date: entry?.entry_date ?? todayLocalISODate(),
      category: entry?.category ?? draft?.category ?? "",
      subcategory: entry?.subcategory ?? draft?.subcategory ?? "",
      title: entry?.title ?? draft?.title ?? "",
      content: entry?.content ?? draft?.content ?? "",
    },
  });
  const selectedCategory = useWatch({ control: form.control, name: "category" });
  const subcategoryOptions =
    categories.find((c) => c.category.toLowerCase() === selectedCategory.trim().toLowerCase())
      ?.subcategories ?? [];

  const { isPending: isSuggesting, structure } = useJournalStructure();
  const [duplicate, setDuplicate] = useState<DuplicateHit | null>(null);

  function onContentBlur() {
    if (entry) return;
    const { category, subcategory, title, content } = form.getValues();
    if (category.trim() || subcategory.trim() || title.trim()) return;
    const text = content.trim();
    if (text.length < MIN_STRUCTURE_LENGTH) return;
    structure(
      text,
      (result) => {
        form.setValue("category", result.category, { shouldValidate: true });
        form.setValue("subcategory", result.subcategory, { shouldValidate: true });
        form.setValue("title", result.title, { shouldValidate: true });
      },
      (message) => toast.error(message),
    );
  }

  async function onSubmit(data: FormValues, allowDuplicate = false) {
    if (entry) {
      const result = await updateJournalEntryAction(entry.id, data);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't save this entry.");
        return;
      }
      toast.success("Entry updated.");
    } else {
      const result = await createJournalEntryAction({ ...data, allow_duplicate: allowDuplicate || undefined });
      if (!result.ok && result.code === "duplicate" && result.conflict) {
        setDuplicate(result.conflict as unknown as DuplicateHit);
        return;
      }
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't save this entry.");
        return;
      }
      const similar = result.data?.similar_entries[0];
      if (similar)
        toast.info(`You've written about this before: ${similar.entry_date} · ${similar.title}`);
      toast.success("Entry added.");
    }
    setDuplicate(null);
    if (onSaved) onSaved();
    else router.push(ROUTES.JOURNAL);
  }

  async function updateDuplicate(target: DuplicateHit) {
    const result = await updateJournalEntryAction(target.id, form.getValues());
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't update that entry.");
      return;
    }
    toast.success("Entry updated. Its earlier text is kept in its history.");
    setDuplicate(null);
    if (onSaved) onSaved();
    else router.push(ROUTES.JOURNAL);
  }

  return (
    <Form {...form}>
      <form
        className={contentAutoFocus ? "flex h-full flex-col gap-4" : "form-stack"}
        onSubmit={form.handleSubmit((data) => onSubmit(data))}
      >
        <FormInputField
          control={form.control}
          label="Title"
          name="title"
          placeholder="e.g. Modal Verbs (Can/Could)"
        />
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div className="flex flex-col gap-1.5">
            <FormInputField
              control={form.control}
              label="Category"
              list="journal-categories"
              name="category"
              placeholder="e.g. Backend"
            />
            <datalist id="journal-categories">
              {categories.map((c) => (
                <option key={c.category} value={c.category} />
              ))}
            </datalist>
          </div>
          <div className="flex flex-col gap-1.5">
            <FormInputField
              control={form.control}
              label="Subcategory"
              list="journal-subcategories"
              name="subcategory"
              placeholder="e.g. Redis"
            />
            <datalist id="journal-subcategories">
              {subcategoryOptions.map((s) => (
                <option key={s} value={s} />
              ))}
            </datalist>
          </div>
        </div>
        <FormInputField control={form.control} label="Date" name="entry_date" type="date" />
        <div
          className={contentAutoFocus ? "flex min-h-0 flex-1 flex-col" : undefined}
          onBlur={onContentBlur}
        >
          <FormTextareaField
            // oxlint-disable-next-line jsx-a11y/no-autofocus -- opt-in only when opening from the quick-capture input, so writing continues in place instead of requiring an extra click
            autoFocus={contentAutoFocus}
            className={contentAutoFocus ? "flex-1 resize-none text-base" : undefined}
            control={form.control}
            label={contentAutoFocus ? undefined : "What did you learn?"}
            name="content"
            rows={contentAutoFocus ? undefined : 8}
            onFocus={(e) =>
              e.currentTarget.setSelectionRange(
                e.currentTarget.value.length,
                e.currentTarget.value.length,
              )
            }
          />
          {!entry && isSuggesting && (
            <p className="ai-badge mt-1.5 inline-flex w-fit items-center gap-1.5 text-xs">
              <Sparkles aria-hidden className="size-3" />
              Suggesting category, subcategory, and title…
            </p>
          )}
        </div>
        {duplicate && (
          <div className="rounded-md border border-warning/40 bg-warning/10 p-3 text-sm" role="alert">
            <p className="text-foreground">
              You already have <span className="font-semibold">{duplicate.title}</span>
              {duplicate.in && <span className="text-muted-foreground"> ({duplicate.in})</span>}.
            </p>
            <div className="mt-2 flex flex-wrap gap-2">
              <Button
                disabled={form.formState.isSubmitting}
                size="sm"
                type="button"
                onClick={() => updateDuplicate(duplicate)}
              >
                Update that entry
              </Button>
              <Button
                disabled={form.formState.isSubmitting}
                size="sm"
                type="button"
                variant="outline"
                onClick={form.handleSubmit((data) => onSubmit(data, true))}
              >
                Save as a new entry
              </Button>
              <Button size="sm" type="button" variant="ghost" onClick={() => setDuplicate(null)}>
                Cancel
              </Button>
            </div>
          </div>
        )}
        <div className="flex justify-end gap-2">
          <Button disabled={form.formState.isSubmitting || isSuggesting || duplicate !== null} type="submit">
            {form.formState.isSubmitting
              ? "Saving…"
              : isSuggesting
                ? "Suggesting…"
                : entry
                  ? "Save changes"
                  : "Add Learning"}
          </Button>
        </div>
      </form>
    </Form>
  );
}
