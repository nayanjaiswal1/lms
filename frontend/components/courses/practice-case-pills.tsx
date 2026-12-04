import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";

interface PracticeCasePillsProps {
  count: number;
  selected: number;
  /** Per-case outcome after a run or submit; omitted before one. */
  passed?: boolean[];
  onSelect: (index: number) => void;
}

export function PracticeCasePills({ count, selected, passed, onSelect }: PracticeCasePillsProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {Array.from({ length: count }, (_, i) => (
        <Button aria-pressed={i === selected}
          className={cn("h-8 gap-1.5 px-3", i === selected ? "bg-muted text-foreground" : "text-muted-foreground")}
          key={i}
          size="sm"
          type="button"
          variant="ghost"
          onClick={() => onSelect(i)}
        >
          {passed && (
            <>
              <span aria-hidden className={cn("h-1.5 w-1.5 rounded-full", passed[i] ? "bg-success" : "bg-destructive")} />
              <span className="sr-only">{passed[i] ? "Passed:" : "Failed:"}</span>
            </>
          )}
          Case {i + 1}
        </Button>
      ))}
    </div>
  );
}
