import type { Segment } from "@/lib/courses/markdown";
import { isLabSessionActive, type GetSessionResponse, type Lab } from "@/lib/labs";
import type { Highlight } from "@/lib/server/highlights";
import { markHighlightsInHtml } from "@/lib/highlights/mark-html";
import { LessonSqlChallenge, LessonSqlRunner } from "@/components/courses/lazy-sql";
import { LessonKnowledgeCheck } from "@/components/courses/lesson-knowledge-check";
import { LessonFigure } from "@/components/courses/lesson-figure";
import { LessonHtml } from "@/components/courses/lesson-html";
import { LessonCodeBlock } from "@/components/courses/lesson-code-block";
import { LessonLabHero } from "@/components/courses/lesson-lab-hero";
import { LessonLabTaskCard } from "@/components/courses/lesson-lab-task-card";
import { LessonLabWorkspacePane } from "@/components/courses/lesson-lab-workspace-pane";

interface ModuleNotesProps {
  moduleId: string;
  segments: Segment[];
  lab?: Lab | null;
  initialSession?: GetSessionResponse | null;
  highlights?: Highlight[];
  disableCodeRun?: boolean;
  disableKnowledgeCheck?: boolean;
}

export function ModuleNotes({
  moduleId,
  segments,
  lab = null,
  initialSession = null,
  highlights = [],
  disableCodeRun = false,
  disableKnowledgeCheck = false,
}: ModuleNotesProps) {
  const isLabOpen = Boolean(lab && initialSession && isLabSessionActive(initialSession.session.status));

  const body = (
    <div className="flex flex-col gap-8">
      {segments.map((segment, index) => {
        switch (segment.type) {
          case "html":
            return (
              <LessonHtml
                html={markHighlightsInHtml(segment.html, highlights, index)}
                key={index}
                segmentIndex={index}
              />
            );
          case "code":
            return (
              <LessonCodeBlock
                key={index}
                locked={disableCodeRun}
                variants={segment.variants}
              />
            );
          case "sql-try":
            return <LessonSqlRunner initialQuery={segment.query} key={index} />;
          case "sql-challenge":
            return (
              <LessonSqlChallenge
                key={index}
                moduleId={moduleId}
                prompt={segment.prompt}
                solution={segment.solution}
                starter={segment.starter}
              />
            );
          case "knowledge-check":
            if (disableKnowledgeCheck) return null;
            return <LessonKnowledgeCheck key={index} moduleId={moduleId} questions={segment.questions} />;
          case "image":
            return (
              <LessonFigure
                alt={segment.alt}
                caption={segment.caption}
                key={index}
                src={segment.src}
              />
            );
          case "lab-launch":
            return lab ? <LessonLabHero key={index} /> : null;
          case "lab-task":
            if (!lab) return null;
            return <LessonLabTaskCard key={index} position={segment.position} />;
        }
      })}
    </div>
  );

  return (
    <article className="flex flex-col gap-4">
      {body}
      {isLabOpen && <LessonLabWorkspacePane />}
    </article>
  );
}
