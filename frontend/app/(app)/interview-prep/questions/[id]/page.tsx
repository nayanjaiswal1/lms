import Link from "next/link";
import { ArrowLeft, Check } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@nayanjaiswal1/kit/ui/tabs";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { PrepTabs } from "@/components/interview-bank/prep-tabs";
import { askClaudePrompt, ImportanceBadge, MasteryBar, StatusBadge } from "@/components/interview-bank/bits";
import { AttemptForm, GenerateAnswerButton, NotesEditor, StarButton } from "@/components/interview-bank/question-controls";
import { JournalMarkdown } from "@/components/journal/journal-markdown";
import { getBankQuestion } from "@/lib/server/interview-bank";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Question" };

const SOURCE_LABEL = { app: "In app", claude: "With Claude", claude_code: "Claude Code" } as const;

function ago(iso: string | null) {
  return iso ? new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }) : "Never";
}

export default async function QuestionPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const q = await getBankQuestion(id);

  return (
    <main className="page-container">
      <PrepTabs />
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="flex min-w-0 gap-3">
          <Link aria-label="Back to question bank" className="mt-1 text-muted-foreground hover:text-foreground" href={ROUTES.INTERVIEW_QUESTIONS}>
            <ArrowLeft className="h-5 w-5" />
          </Link>
          <div className="flex min-w-0 flex-col gap-2">
            <h1 className="page-title">{q.title}</h1>
            <div className="flex flex-wrap items-center gap-2 text-xs">
              <span className="rounded-md bg-muted px-2 py-0.5">{q.topic}</span>
              <ImportanceBadge importance={q.importance} />
              <StatusBadge status={q.status} />
              <span className="text-muted-foreground">Attempted {q.attempt_count} times</span>
            </div>
          </div>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <StarButton id={q.id} starred={q.starred} />
          <CopyButton label="Ask Claude" value={askClaudePrompt(q)} />
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-[1fr_18rem]">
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

          <TabsContent className="card-base mt-4 p-5" value="answer">
            {q.answer ? (
              <JournalMarkdown content={q.answer} />
            ) : (
              <div className="flex flex-col items-start gap-3">
                <p className="text-sm text-muted-foreground">No answer yet. Generate one, or ask Claude to write it into the bank.</p>
                <GenerateAnswerButton id={q.id} />
              </div>
            )}
            <hr className="my-5 border-border" />
            <AttemptForm id={q.id} />
          </TabsContent>

          <TabsContent className="mt-4" value="attempts">
            {q.attempts.length === 0 ? (
              <p className="text-sm text-muted-foreground">No attempts yet.</p>
            ) : (
              <ol className="flex flex-col gap-3">
                {q.attempts.map((a) => (
                  <li className="card-base flex flex-col gap-2 p-4" key={a.id}>
                    <div className="flex items-center justify-between text-xs text-muted-foreground">
                      <span>{ago(a.created_at)} · {SOURCE_LABEL[a.source]}</span>
                      <span className="text-sm font-semibold tabular-nums text-foreground">{a.score}%</span>
                    </div>
                    <p className="whitespace-pre-wrap text-sm">{a.answer}</p>
                    {a.code && <pre className="overflow-x-auto rounded-md bg-muted p-3 font-mono text-xs">{a.code}</pre>}
                    {a.feedback && <p className="whitespace-pre-wrap text-xs text-success">{a.feedback}</p>}
                    {a.gaps.length > 0 && (
                      <ul className="list-disc pl-5 text-xs text-warning">{a.gaps.map((g) => <li key={g}>{g}</li>)}</ul>
                    )}
                  </li>
                ))}
              </ol>
            )}
          </TabsContent>

          <TabsContent className="mt-4" value="related">
            {q.related.length === 0 ? (
              <p className="text-sm text-muted-foreground">No related questions.</p>
            ) : (
              <ul className="card-base divide-y">
                {q.related.map((r) => (
                  <li key={r.id}>
                    <Link className="flex items-center justify-between gap-3 p-3 text-sm hover:bg-muted/50" href={ROUTES.bankQuestion(r.id)}>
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
            <dl className="grid grid-cols-[1fr_auto] gap-y-2">
              <dt className="text-muted-foreground">Attempts</dt><dd className="tabular-nums">{q.attempt_count}</dd>
              <dt className="text-muted-foreground">Last attempt</dt><dd>{ago(q.last_attempt_at)}</dd>
              <dt className="text-muted-foreground">Mastery</dt><dd className="tabular-nums">{q.mastery}%</dd>
            </dl>
            <MasteryBar label="Mastery" value={q.mastery} />
          </section>
          {q.takeaways.length > 0 && (
            <section aria-labelledby="kt" className="card-base p-5">
              <h2 className="mb-3 text-sm font-semibold" id="kt">Key takeaways</h2>
              <ul className="flex flex-col gap-2 text-sm">
                {q.takeaways.map((t) => (
                  <li className="flex gap-2" key={t}><Check aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-success" />{t}</li>
                ))}
              </ul>
            </section>
          )}
        </aside>
      </div>
    </main>
  );
}
