import Link from "next/link";
import { redirect } from "next/navigation";
import { PanelRightOpen, Search } from "lucide-react";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { DueBadge, ImportanceBadge, questionHref, StatusBadge } from "@/components/questions/bits";
import { JournalMarkdown } from "@/components/journal/journal-markdown";
import { MergeDuplicatesButton } from "@/components/learning/notebook/merge-duplicates-button";
import { QuestionDetail } from "@/components/questions/question-detail";
import { QuestionSheet } from "@/components/questions/question-sheet";
import { FilterMenu } from "@/components/learning/notebook/filter-menu";
import { TopicsSidebar } from "@/components/learning/notebook/topics-sidebar";
import { DaysView } from "@/components/learning/days/days-view";
import { TimelineView } from "@/components/journal/timeline-view";
import { countDuplicateQuestions, getQuestion, getQuestionsOverview, learningAccess, listQuestions } from "@/lib/server/questions";
import { IMPORTANCES, STATES, STATE_LABEL, isDue } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";
import { FEATURES } from "@/lib/features";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { LearningActions } from "../_components/learning-actions";

export const metadata = { title: "Notebook" };

const PAGE = 50;

type Params = { q?: string; topic?: string; subject?: string; state?: string; importance?: string; starred?: string; view?: string; question?: string; offset?: string; before?: string; category?: string; subcategory?: string };

function href(p: Params, change: Partial<Params>) {
  const next = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...p, offset: undefined, question: undefined, ...change })) if (v) next.set(k, v);
  const s = next.toString();
  return s ? `${ROUTES.LEARNING_SUBJECTS}?${s}` : ROUTES.LEARNING_SUBJECTS;
}

export default async function NotebookPage({ searchParams }: { searchParams: Promise<Params> }) {
  const p = await searchParams;
  const actions = async () => {
    const [access, perms] = await Promise.all([learningAccess(), getMyPermissions()]);
    return access.knowledge ? <LearningActions canRevise={perms.includes(PERMISSIONS.CONTENT.SRS)} overview={access.questions} /> : null;
  };
  if (p.view === "days") {
    return (
      <div className="flex min-w-0 flex-col gap-4">
        <div className="flex justify-end">{await actions()}</div>
        <DaysView before={p.before} />
      </div>
    );
  }
  if (p.view === "timeline") {
    const { orgFeatures, entitlements } = await getFeatureConfig();
    const on = orgFeatures.includes(FEATURES.NOTEBOOK_TIMELINE) && entitlements.includes(FEATURES.NOTEBOOK_TIMELINE);
    if (!on) redirect(`${ROUTES.LEARNING_SUBJECTS}?view=days`);
    return (
      <div className="flex min-w-0 flex-col gap-4">
        <div className="flex justify-end">{await actions()}</div>
        <TimelineView before={p.before} category={p.category} q={p.q} subcategory={p.subcategory} />
      </div>
    );
  }
  const offset = Math.max(0, Number(p.offset) || 0);
  const [o, page, access, picked, dups, perms] = await Promise.all([
    getQuestionsOverview(),
    listQuestions({ q: p.q, topic: p.topic, subject: p.subject, state: p.state, importance: p.importance, starred: p.starred, offset, limit: PAGE }),
    learningAccess(),
    p.question ? getQuestion(p.question).catch(() => null) : null,
    countDuplicateQuestions().catch(() => ({ groups: 0, extra: 0 })),
    getMyPermissions(),
  ]);

  return (
    <div className={access.knowledge ? "min-w-0" : "grid min-w-0 gap-6 lg:grid-cols-[14rem_minmax(0,1fr)]"}>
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
          <search className="min-w-48 flex-1 lg:min-w-0"><form action={ROUTES.LEARNING_SUBJECTS} className="relative">
            {p.topic && <input name="topic" type="hidden" value={p.topic} />}
            {p.subject && <input name="subject" type="hidden" value={p.subject} />}
            {p.state && <input name="state" type="hidden" value={p.state} />}
            {p.view && <input name="view" type="hidden" value={p.view} />}
            <Search aria-hidden className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input aria-label="Search questions" className="pl-9" defaultValue={p.q} name="q" placeholder="Search questions…" type="search" />
          </form></search>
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
          <AddQuestionDialog topic={p.topic} topics={o.topics.map((t) => t.concept)} />
          {access.knowledge && <LearningActions canRevise={perms.includes(PERMISSIONS.CONTENT.SRS)} overview={access.questions} />}
        </div>

        <div className="flex items-center justify-between gap-3 text-sm">
          <span className="text-muted-foreground tabular-nums">{offset > 0 || page.has_more ? `Showing ${offset + 1}–${offset + page.questions.length}` : page.questions.length === 1 ? "1 question" : `${page.questions.length} questions`}</span>
          <span className="flex items-center gap-4">
            {dups.extra > 0 && <MergeDuplicatesButton extra={dups.extra} />}
            <Link className="text-primary hover:underline" href={ROUTES.HIGHLIGHTS}>Saved highlights</Link>
          </span>
        </div>

        {page.questions.length === 0 ? (
          <EmptyState icon={<Search />} title={o.total ? "No questions match" : "No questions yet"}>
            {o.total ? "Try another filter." : "Add one, analyze a JD, or let Claude save the questions you discuss."}
          </EmptyState>
        ) : (
          <ul className="card-base divide-y overflow-hidden p-0">
            {page.questions.map((q) => (
              <li className="relative" key={q.id || `${q.concept}/${q.point_key}`}>
                <details className="group">
                  <summary className="flex cursor-pointer list-none items-center justify-between gap-3 py-3 pl-4 pr-14 hover:bg-muted/50 [&::-webkit-details-marker]:hidden">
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
                  <div className="flex flex-col gap-3 px-4 pb-4 text-sm">
                    {q.answer ? <JournalMarkdown content={q.answer} /> : <p className="text-muted-foreground">No answer saved yet.</p>}
                    {q.takeaways.length > 0 && (
                      <ul className="list-disc pl-5 text-muted-foreground">{q.takeaways.map((t) => <li key={t}>{t}</li>)}</ul>
                    )}
                  </div>
                </details>
                <Link
                  aria-label={q.id ? `Open ${q.title}` : `Open ${q.concept} notes`}
                  className="absolute right-3 top-2.5 flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                  href={q.id ? href(p, { question: q.id }) : questionHref(q)}
                  scroll={false}
                >
                  <PanelRightOpen aria-hidden className="size-4" />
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
  );
}
