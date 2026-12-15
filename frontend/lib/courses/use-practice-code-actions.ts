"use client";

import { useRef } from "react";
import { toast } from "sonner";
import type { CodeEditorInstance } from "@nayanjaiswal1/kit/ui/code-editor";
import { listPracticeSubmissionsAction } from "@/lib/courses/practice-actions";
import { tidyCode } from "@/lib/courses/tidy-code";
import type { PracticeProblem } from "@/lib/courses/practice-types";
import type { usePracticeDrafts } from "@/lib/courses/use-practice-drafts";

const BUILT_IN_FORMATTER = new Set(["javascript", "typescript"]);

export function usePracticeCodeActions(drafts: ReturnType<typeof usePracticeDrafts>, problem: PracticeProblem, tabSize: number, contestId?: string) {
  const editor = useRef<CodeEditorInstance | null>(null);
  const onReady = (instance: CodeEditorInstance) => {
    editor.current = instance;
  };

  const format = () => {
    if (BUILT_IN_FORMATTER.has(drafts.languageFor(problem))) {
      void editor.current?.getAction("editor.action.formatDocument")?.run();
      return;
    }
    const tidy = tidyCode(drafts.codeFor(problem), tabSize);
    if (tidy === null) toast.info("This code has multi-line strings, so it was left as it is.");
    else drafts.setCode(problem, tidy);
  };

  const retrieveLast = async () => {
    const res = await listPracticeSubmissionsAction(problem.id, contestId).catch(() => null);
    if (!res?.ok || !res.data) {
      toast.error(res?.error ?? "Couldn't load your last submission.");
      return;
    }
    const last = res.data[0];
    if (!last) {
      toast.info("You haven't submitted this problem yet.");
      return;
    }
    drafts.setLanguage(problem, last.language);
    drafts.setCodeIn(problem, last.language, last.code);
  };

  return { onReady, format, retrieveLast };
}
