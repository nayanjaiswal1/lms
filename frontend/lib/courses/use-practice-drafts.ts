"use client";

import { useState } from "react";
import type { PracticeProblem } from "@/lib/courses/practice-types";

const draftKey = (userId: string, problemId: string, language: string) => `mf:practice:${userId}:${problemId}:${language}`;

function readDraft(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeDraft(key: string, code: string) {
  try {
    window.localStorage.setItem(key, code);
  } catch {
  }
}

export function usePracticeDrafts(userId: string) {
  const [languages, setLanguages] = useState<Record<string, string>>({});
  const [drafts, setDrafts] = useState<Record<string, string>>({});

  const languageFor = (p: PracticeProblem) => languages[p.id] ?? p.last_submission?.language ?? p.content.languages[0] ?? "python";

  const codeFor = (p: PracticeProblem) => {
    const language = languageFor(p);
    const key = draftKey(userId, p.id, language);
    const submitted = p.last_submission?.language === language ? p.last_submission.code : undefined;
    return drafts[key] ?? readDraft(key) ?? submitted ?? p.content.starter_code?.[language] ?? "";
  };

  const setCodeIn = (p: PracticeProblem, language: string, code: string) => {
    const key = draftKey(userId, p.id, language);
    writeDraft(key, code);
    setDrafts((prev) => ({ ...prev, [key]: code }));
  };

  const setCode = (p: PracticeProblem, code: string) => setCodeIn(p, languageFor(p), code);

  const setLanguage = (p: PracticeProblem, language: string) => setLanguages((prev) => ({ ...prev, [p.id]: language }));

  const resetCode = (p: PracticeProblem) => setCode(p, p.content.starter_code?.[languageFor(p)] ?? "");

  return { languageFor, codeFor, setCode, setCodeIn, setLanguage, resetCode };
}
