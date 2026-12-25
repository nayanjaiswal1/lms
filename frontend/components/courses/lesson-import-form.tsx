"use client";

import { useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { importLessonsAction } from "@/lib/courses/actions";
import type { LessonImportResult } from "@/lib/courses/lesson-import";

const MAX_FILE_BYTES = 900_000;

interface Loaded {
  format: "csv" | "json";
  content: string;
  check: LessonImportResult;
}

export function LessonImportForm({ courseId }: { courseId: string }) {
  const router = useRouter();
  const [file, setFile] = useState<Loaded | null>(null);
  const [pending, startTransition] = useTransition();

  function choose(selected: File | undefined) {
    setFile(null);
    if (!selected) return;
    if (selected.size > MAX_FILE_BYTES) {
      toast.error("This file is too large. Use a file under 900 KB.");
      return;
    }
    startTransition(async () => {
      const content = await selected.text();
      const format = selected.name.toLowerCase().endsWith(".json") ? "json" : "csv";
      const result = await importLessonsAction(courseId, { format, content, dry_run: true });
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Could not read this file.");
        return;
      }
      setFile({ format, content, check: result.data });
    });
  }

  function save() {
    if (!file) return;
    startTransition(async () => {
      const result = await importLessonsAction(courseId, { format: file.format, content: file.content, dry_run: false });
      if (!result.data?.imported) {
        toast.error(result.error ?? "Nothing was imported.");
        return;
      }
      toast.success(`${result.data.lessons} lessons imported.`);
      setFile(null);
      router.refresh();
    });
  }

  return (
    <section aria-labelledby="import-heading" className="card-base mt-8 flex flex-col gap-4 p-5">
      <div>
        <h2 className="section-title" id="import-heading">Import lessons</h2>
        <p className="text-sm text-muted-foreground">
          Upload a CSV file with the columns section, title and content (estimated_minutes and is_free_preview are optional), or a JSON list with the same fields. The file is checked first and nothing is saved until you confirm.
        </p>
      </div>
      <Input accept=".csv,.json,text/csv,application/json" aria-label="Lessons file" disabled={pending} type="file" onChange={(e) => choose(e.target.files?.[0])} />
      <div aria-live="polite" className="flex flex-col gap-3 text-sm">
        {pending && <p className="text-muted-foreground">Working…</p>}
        {file && file.check.errors.length > 0 && (
          <>
            <p className="font-medium text-destructive">Fix {file.check.errors.length} {file.check.errors.length === 1 ? "problem" : "problems"} and choose the file again:</p>
            <ul className="max-h-60 list-disc overflow-y-auto pl-5">
              {file.check.errors.map((e) => <li key={`${e.row}-${e.field}-${e.message}`}>Row {e.row}, {e.field}: {e.message}</li>)}
            </ul>
          </>
        )}
        {file && file.check.errors.length === 0 && (
          <>
            <p>
              {file.check.lessons} lessons are ready.
              {file.check.new_sections.length > 0 && ` New sections: ${file.check.new_sections.join(", ")}.`}
            </p>
            <Button className="w-fit" disabled={pending} onClick={save}>Import {file.check.lessons} lessons</Button>
          </>
        )}
      </div>
    </section>
  );
}
