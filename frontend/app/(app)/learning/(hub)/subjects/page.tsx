import Link from "next/link";
import { redirect } from "next/navigation";
import { PenLine, Search, SearchX } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { DueBadge, HiddenAnswer, ImportanceBadge, questionHref, StatusBadge } from "@/components/questions/bits";
import { MergeDuplicatesButton } from "@/components/learning/notebook/merge-duplicates-button";
import { getConcepts } from "@/lib/server/concepts";
import { QuestionDetail } from "@/components/questions/question-detail";
import { QuestionSheet } from "@/components/questions/question-sheet";
import { OpenTab } from "@/components/learning/notebook/open-tab";
import { FilterMenu } from "@/components/learning/notebook/filter-menu";
import { TopicsSidebar } from "@/components/learning/notebook/topics-sidebar";
import { DaysView } from "@/components/learning/days/days-view";
import { findQuestions } from "@/lib/learning/find";
import { TimelineView } from "@/components/journal/timeline-view";
import { countDuplicateQuestions, getQuestion, getQuestionsOverview, learningAccess, listQuestions } from "@/lib/server/questions";
import { IMPORTANCES, STATES, STATE_LABEL, isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";
import { FEATURES } from "@/lib/features";
import { getFeatureConfig } from "@/lib/server/features";

export const metadata = { title: "Notebook" };

const PAGE = 50;

type Params = { mc?: string; ww?: string; re?: string; q?: string; topic?: string; subject?: string; state?: string; importance?: string; starred?: string; view?: string; question?: string; offset?: string; before?: string; category?: string; subcategory?: string };

function href(p: Params, change: Partial<Params>) {
  const next = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...p, offset: undefined, question: undefined, ...change })) if (v) next.set(k, v);
  const s = next.toString();
  return s ? `${ROUTES.LEARNING_SUBJECTS}?${s}` : ROUTES.LEARNING_SUBJECTS;
}

export default async function NotebookPage({ searchParams }: { searchParams: Promise<Params> }) {
  const p = await searchParams;
  if (p.view === "days") {
    return (
      <div className="flex min-w-0 flex-col gap-4">
        <DaysView before={p.before} q={p.q} subject={p.subject} topic={p.topic} />
      </div>
    );
  }
  if (p.view === "timeline") {
    const { orgFeatures, entitlements } = await getFeatureConfig();
    const on = orgFeatures.includes(FEATURES.NOTEBOOK_TIMELINE) && entitlements.includes(FEATURES.NOTEBOOK_TIMELINE);
    if (!on) redirect(`${ROUTES.LEARNING_SUBJECTS}?view=days`);
    return (
      <div className="flex min-w-0 flex-col gap-4">
        <TimelineView before={p.before} category={p.category} q={p.q} subcategory={p.subcategory} />
      </div>
    );
  }
  const offset = Math.max(0, Number(p.offset) || 0);
  const opts = { q: p.q ?? "", matchCase: p.mc === "1", wholeWord: p.ww === "1", regex: p.re === "1" };
  const advanced = Boolean(opts.q) && (opts.matchCase || opts.wholeWord || opts.regex);
  const [o, listed, access, picked, dups] = await Promise.all([
    getQuestionsOverview(),
    listQuestions({ q: advanced ? undefined : p.q, topic: p.topic, subject: p.subject, state: p.state, importance: p.importance, starred: p.starred, offset: advanced ? 0 : offset, limit: advanced ? 500 : PAGE }),
    learningAccess(),
    p.question ? getQuestion(p.question).catch(() => null) : null,
    countDuplicateQuestions().catch(() => ({ groups: 0, extra: 0 })),
  ]);

  const page = advanced ? { questions: findQuestions(listed.questions, opts), has_more: false } : listed;

  // A stale link (renamed or merged topic) should say so, not "No questions match".
  // Only checked when the list is empty; notebook pages count too (a folder can hold notes and no questions).
  let missing: string | undefined;
  let notesOnly = false;
  if (page.questions.length === 0 && (p.subject || p.topic)) {
    const known = [...o.topics, ...(access.knowledge ? await getConcepts().catch(() => []) : [])];
    const name = (p.topic || p.subject) as string;
    const found = known.some((t) => (p.topic ? t.concept === p.topic : t.subject === p.subject));
    if (!found) missing = name;
    else notesOnly = !o.topics.some((t) => (p.topic ? t.concept === p.topic : t.subject === p.subject));
  }

  if (access.knowledge && picked)
    return (
      <div className="min-w-0 max-w-3xl">
        <OpenTab href={ROUTES.learningQuestion(picked.id)} title={picked.title} />
        <QuestionDetail access={access} flat q={picked} />
      </div>
    );

  return (
    <div className={access.knowledge ? "min-w-0" : "grid min-w-0 gap-6 lg:grid-cols-[14rem_minmax(0,1fr)]"}>
      {picked && <OpenTab href={ROUTES.learningQuestion(picked.id)} title={picked.title} />}
      {picked && (
        <QuestionSheet closeHref={href(p, { question: undefined })}>
          <QuestionDetail access={access} q={picked} />
        </QuestionSheet>
      )}
      {/* The layout sidebar covers topics when the notebook is on. */}
      {!access.knowledge && <TopicsSidebar active={p.topic} topics={o.topics} />}
      <div className="flex min-w-0 flex-col gap-4">
        {/* One toolbar line (VS Code style); wraps only below lg. */}
        <div className="flex flex-wrap items-center gap-2 lg:flex-nowrap">
          <FilterMenu
            label="Status"
            options={[
              { label: "All", href: href(p, { state: undefined, starred: undefined }), active: !p.state && !p.starred },
              ...STATES.map((st) => ({ label: STATE_LABEL[st], href: href(p, { state: st, starred: undefined }), active: p.state === st })),
              { label: "Starred", href: href(p, { state: undefined, starred: "true" }), active: p.starred === "true" },
            ]}
          />
          <FilterMenu
            label="Priority"
            options={[
              { label: "All", href: href(p, { importance: undefined }), active: !p.importance },
              ...IMPORTANCES.map((i) => ({ label: i.charAt(0).toUpperCase() + i.slice(1), href: href(p, { importance: i }), active: p.importance === i })),
            ]}
          />
          {/* With the explorer, Add question sits in its header. */}
          {!access.knowledge && <AddQuestionDialog topic={p.topic} topics={o.topics.map((t) => t.concept)} />}
        </div>

        <div className="flex items-center justify-between gap-3 text-sm">
          <span className="text-muted-foreground tabular-nums">{page.questions.length === 0 ? null : offset > 0 || page.has_more ? `Showing ${offset + 1}–${offset + page.questions.length}` : page.questions.length === 1 ? "1 question" : `${page.questions.length} questions`}</span>
          {dups.extra > 0 && <MergeDuplicatesButton extra={dups.extra} />}
        </div>

        {page.questions.length === 0 ? (
          o.total === 0 ? (
            <EmptyState icon={<Search />} title="No questions yet">
              Add one, analyze a JD, or let Claude save the questions you discuss.
            </EmptyState>
          ) : missing ? (
            <EmptyState icon={<SearchX />} title={`No topic named “${missing}”`}>
              <span className="flex flex-col items-center gap-3">
                It may have been renamed or merged.
                <Button asChild size="sm" variant="outline">
                  <Link href={ROUTES.LEARNING_SUBJECTS}>All topics</Link>
                </Button>
              </span>
            </EmptyState>
          ) : notesOnly && !p.q && !p.state && !p.importance && !p.starred ? (
            <EmptyState icon={<Search />} title={`No questions in “${p.topic || p.subject}” yet`}>
              Use Add question in the explorer, or open the page to read its notes.
            </EmptyState>
          ) : (
            <EmptyState icon={<SearchX />} title="No questions match">
              <span className="flex flex-col items-center gap-3">
                Nothing matches these filters.
                <Button asChild size="sm" variant="outline">
                  <Link href={href(p, { q: undefined, state: undefined, importance: undefined, starred: undefined })}>Clear filters</Link>
                </Button>
              </span>
            </EmptyState>
          )
        ) : (
          <ul className="card-base divide-y overflow-hidden p-0">
            {page.questions.map((q) => (
              <li className="relative" key={q.id || `${q.concept}/${q.point_key}`}>
                <details className="group">
                  <summary className="flex cursor-pointer list-none items-center justify-between gap-3 py-3 pl-4 pr-4 hover:bg-muted/50 [&::-webkit-details-marker]:hidden">
                    <span className="flex min-w-0 flex-col gap-0.5">
                      <span className="text-sm font-medium">
                        {q.starred && <span aria-label="Starred" className="mr-1 text-warning">★</span>}
                        {q.title}
                      </span>
                      {(!p.topic || q.mastery > 0) && (
                        <span className="text-xs text-muted-foreground">{[!p.topic && q.concept, q.mastery > 0 && `${q.mastery}% mastery`].filter(Boolean).join(" · ")}</span>
                      )}
                    </span>
                    <span className="flex shrink-0 items-center gap-2">
                      {q.importance !== "medium" && <span className="hidden sm:inline"><ImportanceBadge importance={q.importance} /></span>}
                      {isDue(q) ? <DueBadge /> : <StatusBadge status={q.status} />}
                    </span>
                  </summary>
                  <div className="flex flex-col items-start gap-3 px-4 pb-4 text-sm">
                    {q.id ? (
                      <Link className="inline-flex min-h-11 items-center gap-2 rounded-md bg-primary px-3 font-medium text-primary-foreground hover:bg-primary/90 lg:min-h-9" href={href(p, { question: q.id })} scroll={false}>
                        <PenLine aria-hidden className="size-4" />
                        Practise
                      </Link>
                    ) : (
                      <Link className="inline-flex min-h-11 items-center text-primary hover:underline lg:min-h-9" href={questionHref(q)}>
                        Open notes
                      </Link>
                    )}
                    {q.answer ? <div className="w-full"><HiddenAnswer answer={q.answer} takeaways={q.takeaways} /></div> : <p className="text-muted-foreground">No answer saved yet.</p>}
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
    </div>
  );
}
