"use client";

import { cn } from "@/lib/utils";
import { PRACTICE_DIFFICULTY } from "@/lib/courses/practice-types";
import { useI18n } from "@/lib/i18n/context";

interface PracticeDifficultyProps {
  difficulty: string;
  className?: string;
}

export function PracticeDifficulty({ difficulty, className }: PracticeDifficultyProps) {
  const { text } = useI18n();
  const style = PRACTICE_DIFFICULTY[difficulty] ?? { label: difficulty, className: "text-muted-foreground" };
  return <span className={cn("shrink-0 rounded-full bg-muted px-2.5 py-0.5 text-sm font-medium", style.className, className)}>{text(style.label)}</span>;
}
