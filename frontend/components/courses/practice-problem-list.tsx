import { Bookmark, CheckCircle2, Circle, List } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";
import { PracticeDifficulty } from "@/components/courses/practice-difficulty";
import { cn } from "@/lib/utils";
import type { PracticeProblem } from "@/lib/courses/practice-types";

interface PracticeProblemListProps {
  problems: PracticeProblem[];
  index: number;
  solvedIds: ReadonlySet<string>;
  bookmarkedIds: ReadonlySet<string>;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSelect: (problemId: string) => void;
}

/** The "Problem List" drawer that slides in from the left. */
export function PracticeProblemList({ problems, index, solvedIds, bookmarkedIds, open, onOpenChange, onSelect }: PracticeProblemListProps) {
  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetTrigger asChild>
        <Button aria-label={`Problem list, problem ${index + 1} of ${problems.length}`} className="gap-2" size="sm" type="button" variant="ghost">
          <List aria-hidden className="h-4 w-4" />
          <span className="hidden sm:inline">Problem List</span>
          <span className="tabular-nums text-muted-foreground">{index + 1}/{problems.length}</span>
        </Button>
      </SheetTrigger>
      <SheetContent aria-describedby={undefined} className="overflow-y-auto" side="left">
        <SheetHeader>
          <SheetTitle>Problem List ({solvedIds.size}/{problems.length} solved)</SheetTitle>
        </SheetHeader>
        <ul className="flex flex-col">
          {problems.map((p, i) => (
            <li key={p.id}>
              <Button aria-current={i === index ? "true" : undefined}
                className={cn("h-auto w-full justify-start gap-3 whitespace-normal py-2.5 text-left", i === index && "bg-muted")}
                type="button"
                variant="ghost"
                onClick={() => {
                  onSelect(p.id);
                  onOpenChange(false);
                }}
              >
                {solvedIds.has(p.id)
                  ? <CheckCircle2 aria-label="Solved" className="h-4 w-4 shrink-0 text-success" />
                  : <Circle aria-label="Not solved" className="h-4 w-4 shrink-0 text-muted-foreground" />}
                <span className="min-w-0 flex-1">{i + 1}. {p.title}</span>
                {bookmarkedIds.has(p.id) && <Bookmark aria-label="Bookmarked" className="h-4 w-4 shrink-0 fill-current text-warning" />}
                <PracticeDifficulty difficulty={p.difficulty} />
              </Button>
            </li>
          ))}
        </ul>
      </SheetContent>
    </Sheet>
  );
}
