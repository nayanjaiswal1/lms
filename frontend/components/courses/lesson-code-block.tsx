"use client";

import { useState } from "react";
import { Lock } from "lucide-react";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { LessonCodeRunner } from "@/components/courses/lesson-code-runner";
import { LessonStaticCodeBlock } from "@/components/courses/lesson-static-code-block";
import type { CodeVariant } from "@/lib/courses/markdown";
import { RUNNABLE_LANGUAGES, isRunnableLanguage } from "@/lib/courses/runnable-languages";

interface LessonCodeBlockProps {
  variants: CodeVariant[];
  locked?: boolean;
  lockedHint?: string;
}

export function LessonCodeBlock({ variants, locked = false, lockedHint }: LessonCodeBlockProps) {
  const [selectedIndex, setSelectedIndex] = useState(0);
  const variant = variants[selectedIndex] ?? variants[0];
  const original = variant.language.trim().toLowerCase();

  if (!original && variants.length === 1) {
    return <LessonStaticCodeBlock code={variant.code} language={variant.language} />;
  }

  const runnable = !locked && isRunnableLanguage(original);

  const lockIcon = locked && lockedHint && isRunnableLanguage(original) && (
    <span className="flex items-center gap-1 text-xs text-muted-foreground">
      <Lock aria-hidden className="h-3 w-3" />
      {lockedHint}
    </span>
  );

  const label =
    variants.length > 1 ? (
      <div className="flex items-center gap-1.5">
        <Select value={String(selectedIndex)} onValueChange={(v) => setSelectedIndex(Number(v))}>
          <SelectTrigger
            aria-label="Code block language"
            className="h-6 w-auto gap-1 border-none bg-transparent px-1.5 text-xs font-semibold text-muted-foreground shadow-none hover:bg-muted"
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {variants.map((v, i) => (
              <SelectItem key={i} value={String(i)}>
                {RUNNABLE_LANGUAGES[v.language.trim().toLowerCase()] ?? v.language}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {lockIcon}
      </div>
    ) : (
      <div className="flex items-center gap-1.5">
        <span className="text-xs font-semibold text-muted-foreground">
          {RUNNABLE_LANGUAGES[original] ?? variant.language}
        </span>
        {lockIcon}
      </div>
    );

  return runnable ? (
    <LessonCodeRunner initialCode={variant.code} key={selectedIndex} language={original} languageSwitcher={label} />
  ) : (
    <LessonStaticCodeBlock code={variant.code} key={selectedIndex} language={variant.language} languageSwitcher={label} />
  );
}
