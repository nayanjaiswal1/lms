"use client";

import { useRef, useState } from "react";
import { ChevronDown, ChevronUp } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";
import { voteAction } from "@/lib/discussions/actions";

const SAVE_WAIT_MS = 500;

interface VoteButtonsProps {
  threadId: string;
  targetId: string;
  initialScore: number;
  initialVote: number;
}

export function VoteButtons({ threadId, targetId, initialScore, initialVote }: VoteButtonsProps) {
  const [vote, setVote] = useState(initialVote);
  const saved = useRef(initialVote);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  function choose(value: number) {
    const next = vote === value ? 0 : value;
    setVote(next);
    clearTimeout(timer.current);
    timer.current = setTimeout(async () => {
      if (next === saved.current) return;
      const result = await voteAction(threadId, targetId, next);
      if (result.error) {
        toast.error(result.error);
        setVote(saved.current);
        return;
      }
      saved.current = next;
    }, SAVE_WAIT_MS);
  }

  return (
    <div className="flex flex-col items-center">
      <Button aria-label="Vote up" aria-pressed={vote === 1} className={cn("touch-target", vote === 1 && "text-primary")} size="icon" variant="ghost" onClick={() => choose(1)}>
        <ChevronUp aria-hidden className="h-5 w-5" />
      </Button>
      <span aria-label="Score" className="text-sm font-semibold tabular-nums">{initialScore - initialVote + vote}</span>
      <Button aria-label="Vote down" aria-pressed={vote === -1} className={cn("touch-target", vote === -1 && "text-primary")} size="icon" variant="ghost" onClick={() => choose(-1)}>
        <ChevronDown aria-hidden className="h-5 w-5" />
      </Button>
    </div>
  );
}
