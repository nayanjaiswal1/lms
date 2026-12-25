"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Briefcase, Compass, TrendingUp, RefreshCw, Target, Users,
  Sprout, Puzzle, Layers, Gem,
  type LucideIcon,
} from "lucide-react";
import { LEARNING_GOAL_OPTIONS as GOALS } from "@/lib/constants";
import { cn } from "@/lib/utils";

type LearningGoalValue = (typeof GOALS)[number]["value"];
type SkillLevelValue = "beginner" | "some_experience" | "intermediate" | "advanced";

const GOAL_DETAILS: Record<LearningGoalValue, { subtitle: string; icon: LucideIcon }> = {
  get_first_job:    { subtitle: "Land my first role in tech",               icon: Briefcase },
  switch_company:   { subtitle: "Move to a new team, company or field",     icon: Compass },
  become_senior:    { subtitle: "Grow into a senior role",                  icon: TrendingUp },
  learn_technology: { subtitle: "Pick up a new stack or keep up with trends", icon: RefreshCw },
  crack_interviews: { subtitle: "Prepare for upcoming interviews",          icon: Target },
  upskill_team:     { subtitle: "Train the people I work with",             icon: Users },
};

export const LEARNING_GOAL_OPTIONS: { value: LearningGoalValue; title: string; subtitle: string; icon: LucideIcon }[] =
  GOALS.map((g) => ({ value: g.value, title: g.label, ...GOAL_DETAILS[g.value] }));

export const SKILL_OPTIONS: { value: SkillLevelValue; title: string; subtitle: string; icon: LucideIcon }[] = [
  { value: "beginner",        title: "Beginner",        subtitle: "Little to no experience — starting from scratch", icon: Sprout },
  { value: "some_experience", title: "Some experience", subtitle: "Tried a few things, still building fundamentals",  icon: Puzzle },
  { value: "intermediate",    title: "Intermediate",    subtitle: "Comfortable with the basics, ready to go deeper",  icon: Layers },
  { value: "advanced",        title: "Advanced",        subtitle: "Strong foundation, looking for expert-level content", icon: Gem },
];

interface SelectionCardProps {
  selected: boolean;
  onClick: () => void;
  title: string;
  subtitle: string;
  icon?: LucideIcon;
}

export function SelectionCard({ selected, onClick, title, subtitle, icon: Icon }: SelectionCardProps) {
  return (
    <Button className={cn(
        "card-interactive flex w-full items-center gap-3 p-3 text-start transition-all duration-normal",
        selected ? "ring-2 ring-primary bg-primary/5 border-primary/30" : "",
      )}
      type="button"
      variant="unstyled"
      onClick={onClick}
    >
      {Icon && (
        <span className={cn(
          "flex h-7 w-7 shrink-0 items-center justify-center rounded-md transition-colors duration-normal",
          selected ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground",
        )}>
          <Icon aria-hidden className="h-3.5 w-3.5" />
        </span>
      )}
      <span className="flex flex-col">
        <span className="text-sm font-semibold text-foreground">{title}</span>
        <span className="text-xs text-muted-foreground">{subtitle}</span>
      </span>
    </Button>
  );
}
