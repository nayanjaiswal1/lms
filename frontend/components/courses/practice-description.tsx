import { CheckCircle2 } from "lucide-react";
import { PromptRenderer } from "@/components/shared/prompt-renderer";
import { PracticeDifficulty } from "@/components/courses/practice-difficulty";
import type { PracticeProblem } from "@/lib/courses/practice-types";

interface PracticeDescriptionProps {
  number: number;
  problem: PracticeProblem;
  solved: boolean;
}

export function PracticeDescription({ number, problem, solved }: PracticeDescriptionProps) {
  const { content } = problem;
  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-start justify-between gap-3">
        <h1 className="min-w-0 break-words text-2xl font-semibold">{number}. {problem.title}</h1>
        {solved && (
          <span className="flex shrink-0 items-center gap-1 pt-1.5 text-sm text-muted-foreground">
            Solved<CheckCircle2 aria-hidden className="h-4 w-4 text-success" />
          </span>
        )}
      </div>
      <div><PracticeDifficulty difficulty={problem.difficulty} /></div>

      <PromptRenderer text={content.prompt} textClassName="text-base leading-relaxed" />

      {content.sample_cases.map((c, i) => (
        <div className="flex flex-col gap-2" key={i}>
          <h2 className="text-base font-semibold">Example {i + 1}:</h2>
          <div className="flex flex-col gap-1 border-l-2 border-border pl-4 font-mono text-sm text-muted-foreground">
            <p className="whitespace-pre-wrap break-all"><strong className="text-foreground">Input: </strong>{c.stdin}</p>
            <p className="whitespace-pre-wrap break-all"><strong className="text-foreground">Output: </strong>{c.expected}</p>
          </div>
        </div>
      ))}

      {content.hidden_count > 0 && (
        <p className="text-sm text-muted-foreground">
          Submit also checks {content.hidden_count} hidden test {content.hidden_count === 1 ? "case" : "cases"}.
        </p>
      )}
    </div>
  );
}
