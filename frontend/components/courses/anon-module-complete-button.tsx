"use client";

import { Check, CheckCircle2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";

interface AnonModuleCompleteButtonProps {
  completed: boolean;
  onToggle: () => void;
  className?: string;
}

export function AnonModuleCompleteButton({ completed, onToggle, className }: AnonModuleCompleteButtonProps) {
  return (
    <Button
      className={cn("w-full sm:w-fit", className)}
      size="sm"
      variant={completed ? "outline" : "default"}
      onClick={(e) => {
        if (e.detail <= 1) onToggle();
      }}
    >
      {completed ? (
        <>
          <CheckCircle2 aria-hidden className="me-2 h-4 w-4" />
          Completed
        </>
      ) : (
        <>
          <Check aria-hidden className="me-2 h-4 w-4" />
          Mark as complete
        </>
      )}
    </Button>
  );
}
