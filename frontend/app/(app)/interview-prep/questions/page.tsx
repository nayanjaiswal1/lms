import Link from "next/link";
import { Search, Star } from "lucide-react";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { PrepTabs } from "@/components/interview-bank/prep-tabs";
import { AddQuestionDialog } from "@/components/interview-bank/add-question-dialog";
import { ImportanceBadge, StatusBadge } from "@/components/interview-bank/bits";
import { getBankOverview, listBankQuestions } from "@/lib/server/interview-bank";
import { IMPORTANCES, STATUSES, STATUS_LABEL } from "@/lib/interview-bank/types";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export const metadata = { title: "Question Bank" };

const PAGE = 50;

type Params = { q?: string; topic?: string; status?: string; importance?: string; offset?: string };

function href(p: Params, change: Partial<Params>) {
  const next = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...p, offset: undefined, ...change })) if (v) next.set(k, v);
  const s = next.toString();
  return s ? `${ROUTES.INTERVIEW_QUESTIONS}?${s}` : ROUTES.INTERVIEW_QUESTIONS;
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

export default async function QuestionBankPage({ searchParams }: { searchParams: Promise<Params> }) {
  const p = await searchParams;
  const offset = Math.max(0, Number(p.offset) || 0);
  const [o, page] = await Promise.all([
    getBankOverview(),
    listBankQuestions({ q: p.q, topic: p.topic, status: p.status, importance: p.importance, offset, limit: PAGE }),
  ]);

  return (
    <main className="page-container">
      <PrepTabs />
      <PageHeader description="A centralized, deduplicated and evolving collection of your interview questions." title="Question Bank">
        <AddQuestionDialog topics={o.topics.map((t) => t.topic)} />
      </PageHeader>

      <div className="grid gap-6 lg:grid-cols-[14rem_1fr]">
        <nav aria-label="Topics" className="flex gap-1 overflow-x-auto lg:flex-col">
          <Link className={cn("flex justify-between gap-3 rounded-md px-3 py-1.5 text-sm", !p.topic ? "bg-primary/10 font-medium text-primary" : "hover:bg-muted")} href={href(p, { topic: undefined })}>
            All questions <span className="tabular-nums text-muted-foreground">{o.total}</span>
          </Link>
          {o.topics.map((t) => (
            <Link
              className={cn("flex justify-between gap-3 whitespace-nowrap rounded-md px-3 py-1.5 text-sm", p.topic === t.topic ? "bg-primary/10 font-medium text-primary" : "hover:bg-muted")}
              href={href(p, { topic: t.topic })}
              key={t.topic}
            >
              <span className="truncate">{t.topic}</span> <span className="tabular-nums text-muted-foreground">{t.total}</span>
            </Link>
          ))}
        </nav>

        <div className="flex min-w-0 flex-col gap-4">
          <search><form action={ROUTES.INTERVIEW_QUESTIONS} className="relative">
            {p.topic && <input name="topic" type="hidden" value={p.topic} />}
            <Search aria-hidden className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input aria-label="Search questions" className="pl-9" defaultValue={p.q} name="q" placeholder="Search questions, topics…" type="search" />
          </form></search>
          <div className="flex flex-wrap gap-2">
            <Chip active={!p.status} to={href(p, { status: undefined })}>All status</Chip>
            {STATUSES.map((s) => <Chip active={p.status === s} key={s} to={href(p, { status: s })}>{STATUS_LABEL[s]}</Chip>)}
          </div>
          <div className="flex flex-wrap gap-2">
            <Chip active={!p.importance} to={href(p, { importance: undefined })}>All importance</Chip>
            {IMPORTANCES.map((i) => <Chip active={p.importance === i} key={i} to={href(p, { importance: i })}><span className="capitalize">{i}</span></Chip>)}
          </div>

          {page.questions.length === 0 ? (
            <EmptyState icon={<Search />} title={o.total ? "No questions match" : "No questions yet"}>
              {o.total ? "Try another filter." : "Add one, analyze a JD, or let Claude save the questions you discuss."}
            </EmptyState>
          ) : (
            <ul className="card-base divide-y">
              {page.questions.map((q) => (
                <li key={q.id}>
                  <Link className="flex flex-col gap-2 p-4 hover:bg-muted/50 sm:flex-row sm:items-center sm:gap-4" href={ROUTES.bankQuestion(q.id)}>
                    <span className="flex min-w-0 flex-1 items-start gap-2">
                      {q.starred && <Star aria-label="Starred" className="mt-0.5 h-4 w-4 shrink-0 fill-warning text-warning" />}
                      <span className="text-sm font-medium">{q.title}</span>
                    </span>
                    <span className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                      <span className="rounded-md bg-muted px-2 py-0.5">{q.topic}</span>
                      <span className="tabular-nums">{q.attempt_count} attempts</span>
                      <StatusBadge status={q.status} />
                      <ImportanceBadge importance={q.importance} />
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
          <div className="flex justify-between text-sm">
            {offset > 0 ? <Link className="text-primary hover:underline" href={href(p, { offset: String(Math.max(0, offset - PAGE)) })}>← Previous</Link> : <span />}
            {page.has_more && <Link className="text-primary hover:underline" href={href(p, { offset: String(offset + PAGE) })}>Next →</Link>}
          </div>
        </div>
      </div>
    </main>
  );
}
