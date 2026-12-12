import Link from "next/link";
import { BookOpen, FileText, Search } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { DueBadge, ImportanceBadge, MasteryBar, questionHref, StatusBadge } from "@/components/questions/bits";
import { JournalMarkdown } from "@/components/journal/journal-markdown";
import { DaysView } from "@/components/learning/days/days-view";
import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import { TimelineStrip } from "@/components/learning/timeline/timeline-strip";
import { getQuestionsOverview, learningAccess, listQuestions } from "@/lib/server/questions";
import { IMPORTANCES, STATES, STATE_LABEL, isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export const metadata = { title: "Notebook" };

const PAGE = 50;

type Params = { q?: string; topic?: string; subject?: string; state?: string; importance?: string; starred?: string; view?: string; offset?: string; before?: string };

function href(p: Params, change: Partial<Params>) {
  const next = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...p, offset: undefined, ...change })) if (v) next.set(k, v);
  const s = next.toString();
  return s ? `${ROUTES.LEARNING_SUBJECTS}?${s}` : ROUTES.LEARNING_SUBJECTS;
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

export default async function NotebookPage({ searchParams }: { searchParams: Promise<Params> }) {
  const access = await learningAccess();
  const p = await searchParams;
  if (access.knowledge && p.view === "days") {
    return (
      <div className="flex min-w-0 flex-col gap-4">
        <NotebookViewSwitch value="days" />
        <DaysView before={p.before} />
      </div>
    );
  }
  const offset = Math.max(0, Number(p.offset) || 0);
  const open = p.view === "answers";
  const [o, page] = await Promise.all([
    getQuestionsOverview(),
    listQuestions({ q: p.q, topic: p.topic, subject: p.subject, state: p.state, importance: p.importance, starred: p.starred, offset, limit: PAGE }),
  ]);
  const current = o.topics.find((t) => t.concept === p.topic);

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <TimelineStrip />
      {access.knowledge && <NotebookViewSwitch value="questions" />}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
        <search className="flex-1"><form action={ROUTES.LEARNING_SUBJECTS} className="relative">
          {p.topic && <input name="topic" type="hidden" value={p.topic} />}
          {p.subject && <input name="subject" type="hidden" value={p.subject} />}
          {p.state && <input name="state" type="hidden" value={p.state} />}
          {p.view && <input name="view" type="hidden" value={p.view} />}
          <Search aria-hidden className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input aria-label="Search questions" className="pl-9" defaultValue={p.q} name="q" placeholder="Search questions…" type="search" />
        </form></search>
        <div className="flex gap-2">
          <AddQuestionDialog topic={p.topic} topics={o.topics.map((t) => t.concept)} />
          <Button asChild variant="outline"><Link href={ROUTES.LEARNING_JD}><FileText aria-hidden className="size-4" />JD prep</Link></Button>
        </div>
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

      <div className="flex flex-wrap items-center gap-2">
        <Chip active={!p.state && !p.starred} to={href(p, { state: undefined, starred: undefined })}>All</Chip>
        {STATES.map((s) => <Chip active={p.state === s} key={s} to={href(p, { state: s })}>{STATE_LABEL[s]}</Chip>)}
        <Chip active={p.starred === "true"} to={href(p, { starred: p.starred ? undefined : "true" })}>Starred</Chip>
        <span aria-hidden className="mx-1 border-l" />
        {IMPORTANCES.map((i) => (
          <Chip active={p.importance === i} key={i} to={href(p, { importance: p.importance === i ? undefined : i })}><span className="capitalize">{i}</span></Chip>
        ))}
        <Link className="ml-auto text-sm text-primary hover:underline" href={href(p, { view: open ? undefined : "answers" })}>{open ? "Hide answers" : "Show answers"}</Link>
        <Link className="text-sm text-primary hover:underline" href={ROUTES.HIGHLIGHTS}>Saved highlights</Link>
      </div>

      {page.questions.length === 0 ? (
        <EmptyState icon={<Search />} title={o.total ? "No questions match" : "No questions yet"}>
          {o.total ? "Try another filter." : "Add one, analyze a JD, or let Claude save the questions you discuss."}
        </EmptyState>
      ) : (
        <ul className="card-base divide-y">
          {page.questions.map((q) => (
            <li key={q.id || `${q.concept}/${q.point_key}`}>
              <details className="group" open={open}>
                <summary className="flex cursor-pointer list-none items-start justify-between gap-3 p-3 hover:bg-muted/50">
                  <span className="flex min-w-0 flex-col gap-0.5">
                    <span className="text-sm font-medium">
                      {q.starred && <span aria-label="Starred" className="mr-1 text-warning">★</span>}
                      {q.title}
                    </span>
                    <span className="text-xs text-muted-foreground">{q.concept} · {q.mastery}% mastery</span>
                  </span>
                  <span className="flex shrink-0 items-center gap-2">
                    <span className="hidden sm:inline"><ImportanceBadge importance={q.importance} /></span>
                    {isDue(q) ? <DueBadge /> : <StatusBadge status={q.status} />}
                  </span>
                </summary>
                <div className="flex flex-col gap-3 px-3 pb-4 text-sm">
                  {q.answer ? <JournalMarkdown content={q.answer} /> : <p className="text-muted-foreground">No answer saved yet.</p>}
                  {q.takeaways.length > 0 && (
                    <ul className="list-disc pl-5 text-muted-foreground">{q.takeaways.map((t) => <li key={t}>{t}</li>)}</ul>
                  )}
                  <Link className="self-start text-primary hover:underline" href={questionHref(q)}>{q.id ? "Practise this question" : "Open in notes"}</Link>
                </div>
              </details>
            </li>
          ))}
        </ul>
      )}
      <div className="flex justify-between text-sm">
        {offset > 0 ? <Link className="text-primary hover:underline" href={href(p, { offset: String(Math.max(0, offset - PAGE)) })}>← Previous</Link> : <span />}
        {page.has_more && <Link className="text-primary hover:underline" href={href(p, { offset: String(offset + PAGE) })}>Next →</Link>}
      </div>
    </div>
  );
}
