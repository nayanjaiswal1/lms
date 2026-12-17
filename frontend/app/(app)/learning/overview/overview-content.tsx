import Link from "next/link";
import { redirect } from "next/navigation";
import { ArrowRight, Brain, CalendarClock, CheckCircle2, CircleHelp, FileText, TriangleAlert } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { askClaudePrompt, MasteryBar, QuestionLink, TopicRow } from "@/components/questions/bits";
import { NewJDDialog } from "@/components/questions/jd-form";
import { getLearner, getQuestionsOverview, learningAccess, type Learner } from "@/lib/server/questions";
import ROUTES from "@/lib/routes";
import { getDueCards } from "@/lib/server/srs";
import { fetchMyProfile } from "@/lib/profile/server";
import { reviewCapOf } from "@/app/(app)/learning/revision/revision-content";

function Stat({ icon, label, value, href, sub }: { icon: React.ReactNode; label: string; value: number; href: string; sub?: string }) {
  return (
    <Link className="flex min-w-0 flex-col gap-1 bg-card p-3 transition-colors hover:bg-muted/50 focus-visible:relative focus-visible:z-10" href={href}>
      <span className="flex items-center gap-1.5 whitespace-nowrap text-xs text-muted-foreground">
        <span aria-hidden className="[&_svg]:size-3.5">{icon}</span>
        {label}
      </span>
      <span className="text-2xl font-bold tabular-nums leading-tight">{value}</span>
      {sub && <span className="truncate text-xs text-muted-foreground">{sub}</span>}
    </Link>
  );
}

const ERR_LABEL: Record<string, string> = { forgot: "forgetting", misconception: "misconceptions", confused: "mixing things up", syntax: "syntax slips", edge_case: "edge cases", other: "other" };

function LearnerCard({ learner }: { learner: Learner }) {
  const b = learner.behavior;
  const trend = b.hit_rate !== undefined && b.hit_rate_7d !== undefined ? b.hit_rate_7d - b.hit_rate : null;
  const facts = [
    `${b.active_days} active ${b.active_days === 1 ? "day" : "days"} in the last 4 weeks`,
    b.peak_hour !== undefined && `Most active around ${b.peak_hour}:00`,
    b.avg_session_min ? `Sessions average ${b.avg_session_min} min` : null,
    b.hit_rate !== undefined && `${b.hit_rate}% answered right${trend ? ` (${trend > 0 ? "+" : ""}${trend} this week)` : ""}`,
    b.top_err && `Most slips: ${ERR_LABEL[b.top_err] ?? b.top_err} (${b.top_err_pct}%)`,
  ].filter(Boolean) as string[];
  return (
    <section aria-labelledby="learner" className="card-base p-5">
      <h2 className="mb-3 font-semibold" id="learner">How you learn</h2>
      <ul className="grid gap-x-6 gap-y-1.5 text-sm text-muted-foreground sm:grid-cols-2 [&_li]:text-foreground">{facts.map((f) => <li key={f}>{f}</li>)}</ul>
      {learner.insights.length > 0 && (
        <ul className="mt-3 flex flex-col gap-1 border-t pt-3 text-sm">{learner.insights.map((n) => <li key={n}>{n}</li>)}</ul>
      )}
      {learner.notes.length > 0 && (
        <ul className="mt-3 flex flex-col gap-1 border-t pt-3 text-sm text-muted-foreground">{learner.notes.map((n) => <li key={n}>{n}</li>)}</ul>
      )}
      <p className="mt-3 text-xs text-muted-foreground">Claude reads this at the start of every session and keeps the notes current.</p>
    </section>
  );
}

// Overview of the question set; shown only in the overview modal.
export async function OverviewContent() {
  const access = await learningAccess();
  if (!access.questions) redirect(ROUTES.LEARNING_MISTAKES);
  const [o, learner, due, profile] = await Promise.all([
    getQuestionsOverview(),
    access.knowledge ? getLearner() : null,
    getDueCards().catch(() => ({ cards: [], total: 0 })),
    fetchMyProfile(),
  ]);
  const round = Math.min(reviewCapOf(profile), due.cards.length);
  const q = (state: string) => `${ROUTES.LEARNING_SUBJECTS}?state=${state}`;

  if (o.total === 0) {
    return (
      <EmptyState icon={<CircleHelp />} title="Start your question set">
        <span className="flex flex-col items-center gap-3">
          Save questions you want to be able to answer. Each one joins your knowledge memory and comes back for revision.
          <span className="flex flex-wrap justify-center gap-2">
            <AddQuestionDialog topics={[]} />
            {access.ai && <NewJDDialog label="Analyze a JD" />}
          </span>
        </span>
      </EmptyState>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      {/* Lead with a doable round today, not the whole backlog. */}
      <section aria-labelledby="today" className="card-base flex flex-col gap-3 p-5 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <h2 className="text-sm text-muted-foreground" id="today">Today</h2>
          <p className="text-xl font-semibold">{round > 0 ? `Revise ${round} ${round === 1 ? "card" : "cards"}` : "Nothing due today"}</p>
          {o.due > 0 && <p className="text-sm text-muted-foreground">{o.due} {o.due === 1 ? "question is" : "questions are"} due in all; the rest come in later rounds.</p>}
        </div>
        {round > 0 && (
          <Button asChild className="shrink-0">
            <Link href={ROUTES.REVIEW}>
              <Brain aria-hidden className="size-4" />
              Start revision
            </Link>
          </Button>
        )}
      </section>

      <section aria-labelledby="ready" className="card-base flex flex-col gap-3 p-5">
        <div className="flex flex-wrap items-end justify-between gap-x-4 gap-y-1">
          <div>
            <h2 className="text-sm text-muted-foreground" id="ready">Overall readiness</h2>
            <span className="text-4xl font-bold tabular-nums">{o.readiness}%</span>
          </div>
          <p className="text-xs text-muted-foreground">Average mastery across all {o.total} questions.</p>
        </div>
        <MasteryBar label="Overall readiness" value={o.readiness} />
        <div className="mt-1 grid grid-cols-2 gap-px overflow-hidden rounded-lg border bg-border sm:grid-cols-4">
          <Stat href={ROUTES.LEARNING_SUBJECTS} icon={<CircleHelp />} label="Questions" sub={o.added_this_week ? `+${o.added_this_week} this week` : undefined} value={o.total} />
          <Stat href={q("due")} icon={<CalendarClock />} label="Due" value={o.due} />
          <Stat href={q("weak")} icon={<TriangleAlert />} label="Weak" value={o.weak} />
          <Stat href={q("mastered")} icon={<CheckCircle2 />} label="Mastered" sub={`of ${o.attempted} attempted`} value={o.mastered} />
        </div>
      </section>

      {learner && learner.behavior.active_days > 0 && <LearnerCard learner={learner} />}

      <div className="grid gap-6 lg:grid-cols-2">
        <section aria-labelledby="perf" className="card-base p-5">
          <h2 className="mb-4 font-semibold" id="perf">By concept</h2>
          <ul className="flex flex-col gap-3">
            {o.topics.slice(0, 10).map((t) => <TopicRow concept={t.concept} key={t.concept} mastery={t.mastery} sub={`${t.attempted}/${t.total} attempted${t.weak ? ` · ${t.weak} weak` : ""}`} />)}
          </ul>
          {o.topics.length > 10 && <Link className="mt-3 inline-block text-sm text-primary hover:underline" href={ROUTES.LEARNING_SUBJECTS}>All concepts</Link>}
        </section>

        <section aria-labelledby="prio" className="card-base p-5">
          <div className="mb-2 flex items-center justify-between gap-2">
            <h2 className="font-semibold" id="prio">Practise next</h2>
            <CopyButton label="Ask Claude" value={askClaudePrompt()} />
          </div>
          {o.priority.length === 0 ? (
            <p className="text-sm text-muted-foreground">Nothing due. Nice.</p>
          ) : (
            <ul className="flex flex-col divide-y">{o.priority.map((p) => <QuestionLink key={p.id} q={p} />)}</ul>
          )}
        </section>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        {o.latest_jd ? (
          <Link className="card-base flex items-center justify-between gap-3 p-4 hover:border-primary/40" href={ROUTES.learningJD(o.latest_jd.id)}>
            <span className="flex items-center gap-3">
              <FileText aria-hidden className="size-5 text-muted-foreground" />
              <span>
                <span className="block text-xs text-muted-foreground">Latest JD</span>
                <span className="text-sm font-medium">{o.latest_jd.title}{o.latest_jd.company && ` · ${o.latest_jd.company}`}</span>
              </span>
            </span>
            <ArrowRight aria-hidden className="size-4" />
          </Link>
        ) : (
          <Link className="card-base flex items-center justify-between gap-3 p-4 hover:border-primary/40" href={ROUTES.LEARNING_JD}>
            <span className="text-sm">Preparing for a role? Map a job description onto your questions.</span>
            <ArrowRight aria-hidden className="size-4" />
          </Link>
        )}
        <Link className="card-base flex items-center justify-between gap-3 p-4 hover:border-primary/40" href={ROUTES.LEARNING_MISTAKES}>
          <span className="text-sm">Mistakes: weak spots from your written work and how they are improving.</span>
          <ArrowRight aria-hidden className="size-4" />
        </Link>
        <Link className="card-base flex items-center justify-between gap-3 p-4 hover:border-primary/40" href={ROUTES.WEEKLY_RECAP}>
          <span className="text-sm">Weekly recap: what you learned and fixed this week.</span>
          <ArrowRight aria-hidden className="size-4" />
        </Link>
      </div>
    </div>
  );
}
