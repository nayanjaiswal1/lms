import { CloudUpload, Loader2, Play } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";

interface PracticeRunButtonsProps {
  /** What is executing now; "other" is a run started on another problem. */
  pending: "run" | "submit" | "other" | null;
  onRun: () => void;
  onSubmit: () => void;
}

export function PracticeRunButtons({ pending, onRun, onSubmit }: PracticeRunButtonsProps) {
  return (
    <div className="flex shrink-0 gap-0.5">
      <Button className="gap-1.5 rounded-r-none" disabled={pending !== null} size="sm" type="button" variant="secondary" onClick={onRun}>
        {pending === "run" ? <Loader2 aria-hidden className="h-4 w-4 animate-spin" /> : <Play aria-hidden className="h-4 w-4 fill-current" />}
        Run
      </Button>
      <Button className="gap-1.5 rounded-l-none font-semibold text-success" disabled={pending !== null} size="sm" type="button" variant="secondary" onClick={onSubmit}>
        {pending === "submit" ? <Loader2 aria-hidden className="h-4 w-4 animate-spin" /> : <CloudUpload aria-hidden className="h-4 w-4" />}
        Submit
      </Button>
    </div>
  );
}
