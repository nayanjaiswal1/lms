import { cn } from "@/lib/utils";
import { PRACTICE_DIFFICULTY } from "@/lib/courses/practice-types";

interface PracticeDifficultyProps {
  difficulty: string;
  className?: string;
}

export function PracticeDifficulty({ difficulty, className }: PracticeDifficultyProps) {
  const style = PRACTICE_DIFFICULTY[difficulty] ?? { label: difficulty, className: "text-muted-foreground" };
  return <span className={cn("shrink-0 rounded-full bg-muted px-2.5 py-0.5 text-sm font-medium", style.className, className)}>{style.label}</span>;
}
