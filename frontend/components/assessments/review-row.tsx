import { CheckCircle2, Hourglass, XCircle } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { cn } from "@/lib/utils";
import { InlineText } from "@/components/shared/prompt-renderer";
import type { ReviewItem } from "@/lib/assessments/types";

function answerList(answer: unknown, key: "selected" | "blanks" | "order"): string[] {
  if (!answer || typeof answer !== "object") return [];
  const list = (answer as Record<string, unknown>)[key];
  return Array.isArray(list) ? list.map((v) => (typeof v === "string" ? v : "")) : [];
}

function OptionList({ item }: { item: ReviewItem }) {
  const picked = new Set(answerList(item.answer, "selected"));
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

function BlankList({ item }: { item: ReviewItem }) {
  const given = answerList(item.answer, "blanks");
  return (
    <ol aria-label="Blanks" className="flex flex-col gap-1.5 pl-6 text-sm">
      {(item.correct_answer?.blanks ?? []).map((accepted, i) => (
        <li className="flex flex-wrap gap-x-4 gap-y-1 rounded-md border border-border px-3 py-2" key={i}>
          <span>Blank {i + 1}: {given[i]?.trim() ? <code>{given[i]}</code> : <em>not answered</em>}</span>
          <span className="text-muted-foreground">Accepted: <code>{accepted}</code></span>
        </li>
      ))}
    </ol>
  );
}

function OrderColumn({ label, lines }: { label: string; lines: string[] }) {
  return (
    <div className="min-w-0 flex-1">
      <p className="mb-1 text-xs font-medium text-muted-foreground">{label}</p>
      <pre className="overflow-x-auto rounded-md border border-border bg-muted p-3 font-mono text-xs">{lines.join("\n")}</pre>
    </div>
  );
}

function OrderReview({ item }: { item: ReviewItem }) {
  const text = new Map((item.options ?? []).map((o) => [o.id, o.text]));
  const lines = (ids: string[]) => ids.map((id) => text.get(id) ?? "");
  const given = answerList(item.answer, "order");
  return (
    <div className="flex flex-col gap-3 pl-6 md:flex-row">
      <OrderColumn
        label={given.length > 0 ? "Your order" : "Not answered. Lines as shown"}
        lines={given.length > 0 ? lines(given) : (item.options ?? []).map((o) => o.text)}
      />
      <OrderColumn label="Correct order" lines={lines(item.correct_answer?.order ?? [])} />
    </div>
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
      {item.type === "fill_blank" && <BlankList item={item} />}
      {item.type === "code_order" && <OrderReview item={item} />}

      {item.type === "coding" && item.coding_result && (
        <p className="pl-6 text-xs text-muted-foreground">
          Tests passed {item.coding_result.tests_passed}/{item.coding_result.tests_total} · {item.coding_result.status}
        </p>
      )}

      {item.explanation && <p className="pl-6 text-sm text-muted-foreground"><InlineText text={item.explanation} /></p>}
    </article>
  );
}
