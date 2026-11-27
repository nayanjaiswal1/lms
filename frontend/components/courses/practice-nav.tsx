import Link from "next/link";
import { ArrowLeft, ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { PracticeProblemList } from "@/components/courses/practice-problem-list";
import type { PracticeProblem } from "@/lib/courses/practice-types";
import ROUTES from "@/lib/routes";

interface PracticeNavProps {
  courseSlug: string;
  problems: PracticeProblem[];
  index: number;
  solvedIds: ReadonlySet<string>;
  bookmarkedIds: ReadonlySet<string>;
  listOpen: boolean;
  onListOpenChange: (open: boolean) => void;
  onSelect: (problemId: string) => void;
  /** The Run and Submit buttons, unless the learner keeps them under the editor. */
  center: React.ReactNode;
  tools: React.ReactNode;
}

export function PracticeNav({ courseSlug, problems, index, solvedIds, bookmarkedIds, listOpen, onListOpenChange, onSelect, center, tools }: PracticeNavProps) {
  return (
    <header className="flex h-12 shrink-0 items-center gap-1 px-2">
      <div className="flex min-w-0 flex-1 items-center gap-0.5">
        <Button asChild size="sm" variant="ghost">
          <Link aria-label="Back to course" href={ROUTES.course(courseSlug)}>
            <ArrowLeft aria-hidden className="h-4 w-4" />
          </Link>
        </Button>
        <PracticeProblemList bookmarkedIds={bookmarkedIds} index={index} open={listOpen} problems={problems} solvedIds={solvedIds} onOpenChange={onListOpenChange} onSelect={onSelect} />
        <Button aria-label="Previous problem" className="hidden sm:inline-flex" disabled={index === 0} size="sm" type="button" variant="ghost"
          onClick={() => onSelect(problems[index - 1].id)}
        >
          <ChevronLeft aria-hidden className="h-4 w-4" />
        </Button>
        <Button aria-label="Next problem" className="hidden sm:inline-flex" disabled={index === problems.length - 1} size="sm" type="button" variant="ghost"
          onClick={() => onSelect(problems[index + 1].id)}
        >
          <ChevronRight aria-hidden className="h-4 w-4" />
        </Button>
      </div>
      {center}
      <div className="flex flex-1 items-center justify-end gap-0.5">{tools}</div>
    </header>
  );
}
