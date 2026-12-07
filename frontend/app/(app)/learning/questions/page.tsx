import Link from "next/link";
import { notFound } from "next/navigation";
import { BookOpen, FileText, Search } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { DueBadge, ImportanceBadge, MasteryBar, StatusBadge } from "@/components/questions/bits";
import { getQuestionsOverview, learningAccess, listQuestions } from "@/lib/server/questions";
import { IMPORTANCES, STATES, STATE_LABEL, isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export const metadata = { title: "Questions" };

const PAGE = 50;

type Params = { q?: string; topic?: string; state?: string; importance?: string; starred?: string; offset?: string };

function href(p: Params, change: Partial<Params>) {
  const next = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...p, offset: undefined, ...change })) if (v) next.set(k, v);
  const s = next.toString();
  return s ? `${ROUTES.LEARNING_QUESTIONS}?${s}` : ROUTES.LEARNING_QUESTIONS;
}

function Chip({ active, to, children }: { active: boolean; to: string; children: React.ReactNode }) {
  return (
    <Link
      aria-current={active ? "true" : undefined}
      className={cn("whitespace-nowrap rounded-pill border px-3 py-1 text-xs", active ? "border-primary bg-primary/10 text-primary" : "text-muted-foreground hover:text-foreground")}
      href={to}
    >
      {children}
    </Link>
  );
}

function ago(iso: string | null) {
  return iso ? new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short" }) : "—";
}

export default async function QuestionsPage({ searchParams }: { searchParams: Promise<Params> }) {
  const access = await learningAccess();
  if (!access.questions) notFound();
  const p = await searchParams;
  const offset = Math.max(0, Number(p.offset) || 0);
  const [o, page] = await Promise.all([
    getQuestionsOverview(),
    listQuestions({ q: p.q, topic: p.topic, state: p.state, importance: p.importance, starred: p.starred, offset, limit: PAGE }),
  ]);
  const current = o.topics.find((t) => t.concept === p.topic);

  return (
    <div className="grid gap-6 lg:grid-cols-[14rem_1fr]">
      <nav aria-label="Concepts" className="flex gap-1 overflow-x-auto lg:max-h-[70vh] lg:flex-col lg:overflow-y-auto">
        <Link className={cn("flex justify-between gap-3 rounded-md px-3 py-1.5 text-sm", !p.topic ? "bg-primary/10 font-medium text-primary" : "hover:bg-muted")} href={href(p, { topic: undefined })}>
          All questions <span className="tabular-nums text-muted-foreground">{o.total}</span>
        </Link>
        {o.topics.map((t) => (
          <Link
            className={cn("flex justify-between gap-3 whitespace-nowrap rounded-md px-3 py-1.5 text-sm", p.topic === t.concept ? "bg-primary/10 font-medium text-primary" : "hover:bg-muted")}
            href={href(p, { topic: t.concept })}
            key={t.concept}
          >
            <span className="truncate" title={t.concept}>{t.concept}</span> <span className="tabular-nums text-muted-foreground">{t.total}</span>
          </Link>
        ))}
      </nav>

      <div className="flex min-w-0 flex-col gap-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <search className="flex-1"><form action={ROUTES.LEARNING_QUESTIONS} className="relative">
            {p.topic && <input name="topic" type="hidden" value={p.topic} />}
            {p.state && <input name="state" type="hidden" value={p.state} />}
            <Search aria-hidden className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input aria-label="Search questions" className="pl-9" defaultValue={p.q} name="q" placeholder="Search questions…" type="search" />
          </form></search>
          <AddQuestionDialog topic={p.topic} topics={o.topics.map((t) => t.concept)} />
          <Button asChild variant="outline"><Link href={ROUTES.LEARNING_JD}><FileText aria-hidden className="size-4" />JD prep</Link></Button>
        </div>

        {current && (
          <div className="card-base flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 flex-1 flex-col gap-1.5">
              <span className="text-sm font-medium">{current.concept} <span className="font-normal text-muted-foreground">· {current.subject}</span></span>
              <MasteryBar label={`${current.concept} mastery`} value={current.mastery} />
              <span className="text-xs text-muted-foreground">{current.mastery}% mastery · {current.attempted}/{current.total} attempted · {current.due} due</span>
            </div>
            {access.knowledge && (
              <Link className="inline-flex items-center gap-1.5 text-sm text-primary hover:underline" href={ROUTES.learningConcept(current.subject, current.concept)}>
                <BookOpen aria-hidden className="size-4" />Notes
              </Link>
            )}
          </div>
        )}

        <div className="flex flex-wrap gap-2">
          <Chip active={!p.state && !p.starred} to={href(p, { state: undefined, starred: undefined })}>All</Chip>
          {STATES.map((s) => <Chip active={p.state === s} key={s} to={href(p, { state: s })}>{STATE_LABEL[s]}</Chip>)}
          <Chip active={p.starred === "true"} to={href(p, { starred: p.starred ? undefined : "true" })}>Starred</Chip>
          <span aria-hidden className="mx-1 border-l" />
          {IMPORTANCES.map((i) => (
            <Chip active={p.importance === i} key={i} to={href(p, { importance: p.importance === i ? undefined : i })}><span className="capitalize">{i}</span></Chip>
          ))}
        </div>

        {page.questions.length === 0 ? (
          <EmptyState icon={<Search />} title={o.total ? "No questions match" : "No questions yet"}>
            {o.total ? "Try another filter." : "Add one, analyze a JD, or let Claude save the questions you discuss."}
          </EmptyState>
        ) : (
          <div className="card-base overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="border-b text-left text-xs text-muted-foreground">
                <tr>
                  <th className="p-3 font-medium" scope="col">Question</th>
                  <th className="hidden p-3 font-medium md:table-cell" scope="col">Concept</th>
                  <th className="p-3 font-medium" scope="col">Status</th>
                  <th className="hidden p-3 font-medium sm:table-cell" scope="col">Importance</th>
                  <th className="hidden p-3 text-right font-medium md:table-cell" scope="col">Mastery</th>
                  <th className="hidden p-3 text-right font-medium lg:table-cell" scope="col">Last seen</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {page.questions.map((q) => (
                  <tr className="hover:bg-muted/50" key={q.id}>
                    <td className="p-3">
                      <Link className="font-medium hover:text-primary" href={ROUTES.learningQuestion(q.id)}>
                        {q.starred && <span aria-label="Starred" className="mr-1 text-warning">★</span>}
                        {q.title}
                      </Link>
                    </td>
                    <td className="hidden p-3 text-muted-foreground md:table-cell">{q.concept}</td>
                    <td className="p-3">{isDue(q) ? <DueBadge /> : <StatusBadge status={q.status} />}</td>
                    <td className="hidden p-3 sm:table-cell"><ImportanceBadge importance={q.importance} /></td>
                    <td className="hidden p-3 text-right tabular-nums md:table-cell">{q.mastery}%</td>
                    <td className="hidden p-3 text-right text-muted-foreground lg:table-cell">{ago(q.last_seen_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <div className="flex justify-between text-sm">
          {offset > 0 ? <Link className="text-primary hover:underline" href={href(p, { offset: String(Math.max(0, offset - PAGE)) })}>← Previous</Link> : <span />}
          {page.has_more && <Link className="text-primary hover:underline" href={href(p, { offset: String(offset + PAGE) })}>Next →</Link>}
        </div>
      </div>
    </div>
  );
}
