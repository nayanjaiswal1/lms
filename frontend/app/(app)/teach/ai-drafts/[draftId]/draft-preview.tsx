import { Check } from "lucide-react";
import type { AIDraft, CodingContent, LabContent, OutlineContent, QuestionsContent } from "@/lib/ai-drafts/types";

function Code({ label, children }: { label: string; children: string }) {
  return (
    <figure className="flex flex-col gap-1">
      <figcaption className="text-sm font-medium">{label}</figcaption>
      <pre className="overflow-x-auto rounded-md bg-muted p-3 text-sm"><code>{children || "(empty)"}</code></pre>
    </figure>
  );
}

function Questions({ content }: { content: QuestionsContent }) {
  return (
    <ol className="flex flex-col gap-4">
      {content.questions.map((q, i) => (
        <li className="card-base flex flex-col gap-3 p-5" key={i}>
          <h2 className="font-medium">{i + 1}. {q.title}</h2>
          <p className="whitespace-pre-wrap text-sm">{q.prompt}</p>
          <ul className="flex flex-col gap-1 text-sm">
            {q.options.map((o) => (
              <li className="flex items-center gap-2" key={o.text}>
                {o.is_correct ? <Check aria-label="Correct" className="h-4 w-4 shrink-0 text-success" /> : <span aria-hidden className="w-4 shrink-0" />}
                {o.text}
              </li>
            ))}
          </ul>
          <p className="text-sm text-muted-foreground">{q.explanation}</p>
        </li>
      ))}
    </ol>
  );
}

function Coding({ content }: { content: CodingContent }) {
  return (
    <article className="card-base flex flex-col gap-4 p-5">
      <h2 className="subsection-title">{content.title}</h2>
      <p className="whitespace-pre-wrap text-sm">{content.prompt}</p>
      <Code label="Starter code">{content.starter_code}</Code>
      <Code label="Solution (learners see it as the locked editorial)">{content.solution}</Code>
      {content.test_cases.map((t, i) => (
        <div className="grid gap-3 sm:grid-cols-2" key={i}>
          <Code label={`Test ${i + 1} input${t.hidden ? " (hidden)" : ""}`}>{t.stdin}</Code>
          <Code label="Expected output">{t.expected}</Code>
        </div>
      ))}
      {content.hints && content.hints.length > 0 && (
        <ol aria-label="Hints" className="list-decimal ps-5 text-sm">{content.hints.map((h) => <li key={h}>{h}</li>)}</ol>
      )}
    </article>
  );
}

function Outline({ content }: { content: OutlineContent }) {
  return (
    <article className="flex flex-col gap-4">
      <header>
        <h2 className="subsection-title">{content.title}</h2>
        <p className="text-sm text-muted-foreground">{content.description}</p>
      </header>
      {content.sections.map((s) => (
        <section className="card-base flex flex-col gap-3 p-5" key={s.title}>
          <h3 className="font-medium">{s.title}</h3>
          <ul className="flex flex-col gap-2 text-sm">
            {s.lessons.map((l, i) => (
              <li key={i}>
                <span className="font-medium">{l.title}</span> <span className="text-muted-foreground">· {l.estimated_minutes} min</span>
                <p className="text-muted-foreground">{l.summary}</p>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </article>
  );
}

function Lab({ content }: { content: LabContent }) {
  return (
    <article className="flex flex-col gap-4">
      <h2 className="subsection-title">{content.title}</h2>
      <Code label="Setup script">{content.setup_script}</Code>
      {content.tasks.map((t) => (
        <section className="card-base flex flex-col gap-3 p-5" key={t.key}>
          <h3 className="font-medium">{t.title} <span className="text-muted-foreground">· {t.points} points</span></h3>
          <p className="whitespace-pre-wrap text-sm">{t.description}</p>
          <Code label="Check script">{t.verification_script}</Code>
          <Code label="Solution">{t.solution_script}</Code>
        </section>
      ))}
    </article>
  );
}

export function DraftPreview({ draft }: { draft: AIDraft }) {
  switch (draft.kind) {
    case "questions":
      return <Questions content={draft.content} />;
    case "coding":
      return <Coding content={draft.content} />;
    case "outline":
      return <Outline content={draft.content} />;
    case "lab":
      return <Lab content={draft.content} />;
  }
}
