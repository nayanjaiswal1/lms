import Link from "next/link";
import { ChevronRight } from "lucide-react";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { askClaudePrompt, DueBadge, HiddenAnswer, ImportanceBadge, StatusBadge, topicHref } from "@/components/questions/bits";
import { QuestionDocument } from "@/components/questions/question-document";
import { DeleteQuestionButton } from "@/components/questions/delete-question-button";
import { GenerateAnswerButton, NotesEditor, PracticeForm, StarButton } from "@/components/questions/question-controls";
import type { QuestionDetail as Detail } from "@/lib/questions/types";
import { isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";

const SOURCE_LABEL = { app: "AI graded", self: "Self rated", claude: "With Claude", claude_code: "Claude Code" } as const;

function day(iso: string | null) {
  return iso ? new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }) : "—";
}

export function QuestionDetail({ q, access, flat = false }: { q: Detail; access: { ai: boolean; knowledge: boolean }; flat?: boolean }) {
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
        {/* Phones: the title gets the full width, actions sit below it. */}
        <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between sm:gap-4">
          {flat ? <span /> : <h1 className="page-title min-w-0 text-pretty">{q.title}</h1>}
          <div className="flex shrink-0 items-center gap-2">
            <StarButton id={q.id} starred={q.starred} />
            <CopyButton label="Ask Claude" value={askClaudePrompt(q)} />
            <DeleteQuestionButton id={q.id} title={q.title} />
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

      {flat && <QuestionDocument q={q} />}

      <section aria-label="Practice" className={flat ? "border-t pt-6" : undefined}>
        <PracticeForm ai={access.ai} id={q.id} />
      </section>

      {!flat && (
      <section aria-labelledby="ans" className="flex flex-col gap-4">
        <h2 className="section-title" id="ans">Answer</h2>
        {q.answer ? (
          <HiddenAnswer answer={q.answer} takeaways={q.takeaways} />
        ) : (
          <div className="flex flex-col items-start gap-3">
            <p className="text-sm text-muted-foreground">No answer yet. {access.ai ? "Generate one, or a" : "A"}sk Claude to write it in.</p>
            {access.ai && <GenerateAnswerButton id={q.id} />}
          </div>
        )}
      </section>
      )}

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

      {!flat && (
      <section aria-labelledby="notes" className="flex flex-col gap-3 border-t pt-6">
        <h2 className="section-title" id="notes">Notes</h2>
        <p className="text-sm text-muted-foreground">
          Saved as a note block on the <Link className="text-primary hover:underline" href={ROUTES.learningConcept(q.subject, q.concept)}>{q.concept}</Link> page.
        </p>
        <NotesEditor id={q.id} notes={q.notes} />
      </section>
      )}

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
