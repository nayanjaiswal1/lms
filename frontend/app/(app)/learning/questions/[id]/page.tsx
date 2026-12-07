import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, BookOpen, Check } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@nayanjaiswal1/kit/ui/tabs";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { askClaudePrompt, DueBadge, ImportanceBadge, MasteryBar, StatusBadge, topicHref } from "@/components/questions/bits";
import { GenerateAnswerButton, NotesEditor, PracticeForm, StarButton } from "@/components/questions/question-controls";
import { JournalMarkdown } from "@/components/journal/journal-markdown";
import { getQuestion, learningAccess } from "@/lib/server/questions";
import { isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Question" };

const SOURCE_LABEL = { app: "AI graded", self: "Self rated", claude: "With Claude", claude_code: "Claude Code" } as const;

function day(iso: string | null) {
  return iso ? new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }) : "—";
}

export default async function QuestionPage({ params }: { params: Promise<{ id: string }> }) {
  const access = await learningAccess();
  if (!access.questions) notFound();
  const { id } = await params;
  const q = await getQuestion(id);
  const due = isDue(q);

  return (
    <>
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="flex min-w-0 gap-3">
          <Link aria-label="Back to questions" className="mt-1 text-muted-foreground hover:text-foreground" href={ROUTES.LEARNING_QUESTIONS}>
            <ArrowLeft className="h-5 w-5" />
          </Link>
          <div className="flex min-w-0 flex-col gap-2">
            <h1 className="page-title">{q.title}</h1>
            <div className="flex flex-wrap items-center gap-2 text-xs">
              <Link className="rounded-md bg-muted px-2 py-0.5 hover:text-primary" href={topicHref(q.concept)}>{q.concept}</Link>
              <ImportanceBadge importance={q.importance} />
              <StatusBadge status={q.status} />
              {due && <DueBadge />}
            </div>
          </div>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <StarButton id={q.id} starred={q.starred} />
          <CopyButton label="Ask Claude" value={askClaudePrompt(q)} />
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_18rem]">
        <Tabs defaultValue="answer">
          <TabsList>
            <TabsTrigger value="answer">Answer</TabsTrigger>
            <TabsTrigger value="attempts">
              Attempts
              {q.attempts.length > 0 && <span className="ml-1.5 text-xs tabular-nums text-muted-foreground">{q.attempts.length}</span>}
            </TabsTrigger>
            <TabsTrigger value="related">Related</TabsTrigger>
            <TabsTrigger value="notes">Notes</TabsTrigger>
          </TabsList>

          <TabsContent className="mt-4 flex flex-col gap-4" value="answer">
            <section aria-label="Practice" className="card-base p-5">
              <PracticeForm ai={access.ai} id={q.id} />
            </section>
            <details className="card-base group p-5" open={!due}>
              <summary className="cursor-pointer text-sm font-semibold">Model answer</summary>
              <div className="mt-4">
                {q.answer ? (
                  <JournalMarkdown content={q.answer} />
                ) : (
                  <div className="flex flex-col items-start gap-3">
                    <p className="text-sm text-muted-foreground">No answer yet. {access.ai ? "Generate one, or a" : "A"}sk Claude to write it in.</p>
                    {access.ai && <GenerateAnswerButton id={q.id} />}
                  </div>
                )}
              </div>
            </details>
          </TabsContent>

          <TabsContent className="mt-4" value="attempts">
            {q.attempts.length === 0 ? (
              <p className="text-sm text-muted-foreground">No attempts yet.</p>
            ) : (
              <ol className="flex flex-col gap-3">
                {q.attempts.map((a) => (
                  <li className="card-base flex flex-col gap-2 p-4" key={a.id}>
                    <div className="flex items-center justify-between text-xs text-muted-foreground">
                      <span>{day(a.created_at)} · {SOURCE_LABEL[a.source]}</span>
                      <span className="text-sm font-semibold tabular-nums text-foreground">{a.score}%</span>
                    </div>
                    {a.answer && <p className="whitespace-pre-wrap text-sm">{a.answer}</p>}
                    {a.code && <pre className="overflow-x-auto rounded-md bg-muted p-3 font-mono text-xs">{a.code}</pre>}
                    {a.feedback && <p className="whitespace-pre-wrap text-xs text-success">{a.feedback}</p>}
                    {a.gaps.length > 0 && <ul className="list-disc pl-5 text-xs text-warning">{a.gaps.map((g) => <li key={g}>{g}</li>)}</ul>}
                  </li>
                ))}
              </ol>
            )}
          </TabsContent>

          <TabsContent className="mt-4" value="related">
            {q.related.length === 0 ? (
              <p className="text-sm text-muted-foreground">No other questions on {q.concept}.</p>
            ) : (
              <ul className="card-base divide-y">
                {q.related.map((r) => (
                  <li key={r.id}>
                    <Link className="flex items-center justify-between gap-3 p-3 text-sm hover:bg-muted/50" href={ROUTES.learningQuestion(r.id)}>
                      <span>{r.title}</span>
                      <StatusBadge status={r.status} />
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </TabsContent>

          <TabsContent className="card-base mt-4 p-5" value="notes">
            <NotesEditor id={q.id} notes={q.notes} />
          </TabsContent>
        </Tabs>

        <aside className="flex flex-col gap-4">
          <section aria-labelledby="ls" className="card-base flex flex-col gap-3 p-5 text-sm">
            <h2 className="font-semibold" id="ls">Learning summary</h2>
            <MasteryBar label="Mastery" value={q.mastery} />
            <dl className="grid grid-cols-[1fr_auto] gap-y-2">
              <dt className="text-muted-foreground">Mastery</dt><dd className="tabular-nums">{q.mastery}%</dd>
              <dt className="text-muted-foreground">Attempts</dt><dd className="tabular-nums">{q.attempt_count}</dd>
              <dt className="text-muted-foreground">Last seen</dt><dd>{day(q.last_seen_at)}</dd>
              <dt className="text-muted-foreground">Next review</dt><dd>{due ? "Now" : day(q.due_at)}</dd>
            </dl>
            {access.knowledge && (
              <Link className="inline-flex items-center gap-1.5 text-primary hover:underline" href={ROUTES.learningConcept(q.subject, q.concept)}>
                <BookOpen aria-hidden className="size-4" />{q.concept} notes
              </Link>
            )}
          </section>
          {q.takeaways.length > 0 && (
            <section aria-labelledby="kt" className="card-base p-5">
              <h2 className="mb-3 text-sm font-semibold" id="kt">Key takeaways</h2>
              <ul className="flex flex-col gap-2 text-sm">
                {q.takeaways.map((t) => <li className="flex gap-2" key={t}><Check aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-success" />{t}</li>)}
              </ul>
            </section>
          )}
        </aside>
      </div>
    </>
  );
}
