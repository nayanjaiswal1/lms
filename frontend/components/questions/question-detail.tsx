import Link from "next/link";
import { ChevronRight } from "lucide-react";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { askClaudePrompt, DueBadge, ImportanceBadge, StatusBadge, topicHref } from "@/components/questions/bits";
import { GenerateAnswerButton, NotesEditor, PracticeForm, StarButton } from "@/components/questions/question-controls";
import { JournalMarkdown } from "@/components/journal/journal-markdown";
import type { QuestionDetail as Detail } from "@/lib/questions/types";
import { isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";

const SOURCE_LABEL = { app: "AI graded", self: "Self rated", claude: "With Claude", claude_code: "Claude Code" } as const;

function day(iso: string | null) {
  return iso ? new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }) : "—";
}

export function QuestionDetail({ q, access }: { q: Detail; access: { ai: boolean; knowledge: boolean } }) {
  const due = isDue(q);

  return (
    <div className="flex min-w-0 flex-col gap-8">
      <header className="flex flex-col gap-3">
        <nav aria-label="Breadcrumb" className="flex flex-wrap items-center gap-1 text-xs text-muted-foreground">
          <span>{q.subject}</span>
          <ChevronRight aria-hidden className="size-3" />
          <Link className="hover:text-foreground" href={topicHref(q.concept)}>{q.concept}</Link>
          {access.knowledge && (
            <>
              <span aria-hidden>·</span>
              <Link className="text-primary hover:underline" href={ROUTES.learningConcept(q.subject, q.concept)}>Topic notes</Link>
            </>
          )}
        </nav>
        <div className="flex items-start justify-between gap-4">
          <h1 className="page-title text-balance">{q.title}</h1>
          <div className="flex shrink-0 items-center gap-2">
            <StarButton id={q.id} starred={q.starred} />
            <CopyButton label="Ask Claude" value={askClaudePrompt(q)} />
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <ImportanceBadge importance={q.importance} />
          <StatusBadge status={q.status} />
          {due && <DueBadge />}
        </div>
        <p className="text-sm text-muted-foreground">
          {q.mastery}% mastery · {q.attempt_count} {q.attempt_count === 1 ? "attempt" : "attempts"} · Last seen {day(q.last_seen_at)} · Next review {due ? "now" : day(q.due_at)}
        </p>
      </header>

      <section aria-label="Practice">
        <PracticeForm ai={access.ai} id={q.id} />
      </section>

      <section aria-labelledby="ans" className="flex flex-col gap-4">
        <h2 className="section-title" id="ans">Answer</h2>
        {q.answer ? (
          <JournalMarkdown content={q.answer} />
        ) : (
          <div className="flex flex-col items-start gap-3">
            <p className="text-sm text-muted-foreground">No answer yet. {access.ai ? "Generate one, or a" : "A"}sk Claude to write it in.</p>
            {access.ai && <GenerateAnswerButton id={q.id} />}
          </div>
        )}
        {q.takeaways.length > 0 && (
          <ul className="list-disc pl-5 text-sm text-muted-foreground marker:text-border">
            {q.takeaways.map((t) => <li key={t}>{t}</li>)}
          </ul>
        )}
      </section>

      <section aria-labelledby="att" className="flex flex-col gap-3 border-t pt-6">
        <h2 className="section-title" id="att">Attempts</h2>
        {q.attempts.length === 0 ? (
          <p className="text-sm text-muted-foreground">None yet.</p>
        ) : (
          <ol className="flex flex-col divide-y">
            {q.attempts.map((a) => (
              <li className="flex flex-col gap-2 py-3 first:pt-0" key={a.id}>
                <div className="flex items-baseline justify-between gap-2 text-sm">
                  <span className="text-muted-foreground">{day(a.created_at)} · {SOURCE_LABEL[a.source]}</span>
                  <span className="font-medium tabular-nums">{a.score}%</span>
                </div>
                {a.answer && <p className="whitespace-pre-wrap text-sm">{a.answer}</p>}
                {a.code && <pre className="overflow-x-auto rounded-md bg-muted p-3 font-mono text-xs">{a.code}</pre>}
                {a.feedback && <p className="whitespace-pre-wrap text-sm text-muted-foreground">{a.feedback}</p>}
                {a.gaps.length > 0 && <ul className="list-disc pl-5 text-sm text-muted-foreground">{a.gaps.map((g) => <li key={g}>{g}</li>)}</ul>}
              </li>
            ))}
          </ol>
        )}
      </section>

      <section aria-labelledby="notes" className="flex flex-col gap-3 border-t pt-6">
        <h2 className="section-title" id="notes">Notes</h2>
        <NotesEditor id={q.id} notes={q.notes} />
      </section>

      {q.related.length > 0 && (
        <section aria-labelledby="rel" className="flex flex-col gap-2 border-t pt-6">
          <h2 className="section-title" id="rel">More on {q.concept}</h2>
          <ul className="flex flex-col divide-y">
            {q.related.map((r) => (
              <li key={r.id}>
                <Link className="flex items-center justify-between gap-3 py-2 text-sm hover:text-primary" href={ROUTES.learningQuestion(r.id)} replace>
                  <span className="min-w-0 truncate">{r.title}</span>
                  <StatusBadge status={r.status} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
