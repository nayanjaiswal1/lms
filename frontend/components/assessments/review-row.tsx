import { CheckCircle2, Hourglass, XCircle } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { cn } from "@/lib/utils";
import { InlineText } from "@/components/shared/prompt-renderer";
import type { ReviewItem } from "@/lib/assessments/types";

function selectedIds(answer: unknown): string[] {
  if (answer && typeof answer === "object" && "selected" in answer) {
    const selected = (answer as { selected: unknown }).selected;
    if (Array.isArray(selected)) return selected.filter((id): id is string => typeof id === "string");
  }
  return [];
}

function OptionList({ item }: { item: ReviewItem }) {
  const picked = new Set(selectedIds(item.answer));
  const correct = new Set(item.correct_answer?.selected ?? []);
  if (!item.options || item.options.length === 0) return null;
  return (
    <ul aria-label="Answer options" className="flex flex-col gap-1.5 pl-6">
      {item.options.map((o) => {
        const isPicked = picked.has(o.id);
        const isCorrect = correct.has(o.id);
        return (
          <li
            className={cn(
              "flex flex-wrap items-center gap-2 rounded-md border px-3 py-2 text-sm",
              isCorrect ? "border-ai/40 bg-ai/5" : isPicked ? "border-destructive/40 bg-destructive/5" : "border-border",
            )}
            key={o.id}
          >
            <span className="min-w-0 flex-1"><InlineText text={o.text} /></span>
            {isPicked && <Badge variant="outline">Your answer</Badge>}
            {isCorrect && <Badge variant="secondary">Correct answer</Badge>}
          </li>
        );
      })}
      {picked.size === 0 && <li className="text-xs text-muted-foreground">You did not answer this question.</li>}
    </ul>
  );
}

export function ReviewRow({ item }: { item: ReviewItem }) {
  const correct = item.is_correct === true;
  const ungraded = item.is_correct === null;
  return (
    <article className="card-base flex flex-col gap-2 p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2">
          {ungraded ? (
            <Hourglass aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
          ) : correct ? (
            <CheckCircle2 aria-hidden className="h-4 w-4 shrink-0 text-ai" />
          ) : (
            <XCircle aria-hidden className="h-4 w-4 shrink-0 text-destructive" />
          )}
          <h3 className="text-sm font-semibold">
            {item.position + 1}. <InlineText text={item.prompt || item.title} />
          </h3>
        </div>
        <Badge variant="outline">
          {item.points_awarded}/{item.max_points}
        </Badge>
      </div>

      {item.type === "mcq" && <OptionList item={item} />}

      {item.type === "coding" && item.coding_result && (
        <p className="pl-6 text-xs text-muted-foreground">
          Tests passed {item.coding_result.tests_passed}/{item.coding_result.tests_total} · {item.coding_result.status}
        </p>
      )}

      {item.explanation && <p className="pl-6 text-sm text-muted-foreground"><InlineText text={item.explanation} /></p>}
    </article>
  );
}
