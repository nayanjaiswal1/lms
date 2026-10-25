"use client";

import { useModuleGate } from "@/components/courses/module-gate-provider";
import { useHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings";
import type { KnowledgeCheckQuestion } from "@/lib/courses/markdown";
import { LessonMcqQuestion } from "@/components/courses/lesson-mcq-question";
import { LessonSqlCheckQuestion } from "@/components/courses/lesson-sql-check-question";

interface LessonKnowledgeCheckProps {
  moduleId: string;
  questions: KnowledgeCheckQuestion[];
}

// Layout-only — owns no state of its own. Each question tracks its own
// submit/outcome locally and reports a pass up through useModuleGate(),
// which ModuleCompleteButton reads to decide whether Mark Complete unlocks.
export function LessonKnowledgeCheck({ moduleId, questions }: LessonKnowledgeCheckProps) {
  const hidden = useHideKnowledgeChecks();
  const { passedIds } = useModuleGate();
  if (hidden) return null;
  const passed = questions.filter((q) => passedIds.has(q.id)).length;
  return (
    <section aria-label="Knowledge Check" data-no-highlight className="flex flex-col gap-4">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h3 className="text-lg font-semibold text-foreground">Knowledge Check</h3>
        <p className="text-sm text-muted-foreground">
          {passed}/{questions.length} correct
        </p>
      </div>
      {questions.map((question, index) =>
        question.type === "sql" ? (
          <LessonSqlCheckQuestion index={index + 1} key={question.id} moduleId={moduleId} question={question} />
        ) : (
          <LessonMcqQuestion index={index + 1} key={question.id} moduleId={moduleId} question={question} />
        ),
      )}
    </section>
  );
}
