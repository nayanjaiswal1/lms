import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { cn } from "@/lib/utils";

const DIFFICULTY_CLASS: Record<string, string> = {
  easy: "bg-success/10 text-success border-success/20",
  medium: "bg-warning/10 text-warning border-warning/20",
  hard: "bg-destructive/10 text-destructive border-destructive/20",
};

interface DifficultyBadgeProps {
  difficulty: string;
}

export function DifficultyBadge({ difficulty }: DifficultyBadgeProps) {
  return (
    <Badge className={cn("gap-1.5 rounded-full px-2.5 capitalize", DIFFICULTY_CLASS[difficulty])} variant="outline">
      <span aria-hidden className="size-1.5 shrink-0 rounded-full bg-current" />
      {difficulty}
    </Badge>
  );
}
