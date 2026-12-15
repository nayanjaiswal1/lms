import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { CONTEST_PHASE_LABEL, type ContestPhase } from "@/lib/contests/types";

interface ContestPhaseBadgeProps {
  phase: ContestPhase;
}

export function ContestPhaseBadge({ phase }: ContestPhaseBadgeProps) {
  return <Badge variant={phase === "running" ? "default" : phase === "ended" ? "secondary" : "outline"}>{CONTEST_PHASE_LABEL[phase]}</Badge>;
}
