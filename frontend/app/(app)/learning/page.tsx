import Link from "next/link";
import { redirect } from "next/navigation";
import { ArrowRight, CalendarClock, CheckCircle2, CircleHelp, FileText, TriangleAlert } from "lucide-react";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { askClaudePrompt, MasteryBar, QuestionLink, TopicRow } from "@/components/questions/bits";
import { NewJDDialog } from "@/components/questions/jd-form";
import { getQuestionsOverview, learningAccess } from "@/lib/server/questions";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Overview" };

function Stat({ icon, label, value, href, sub }: { icon: React.ReactNode; label: string; value: number; href: string; sub?: string }) {
  return (
    <Link className="card-base flex items-center gap-3 p-4 hover:border-primary/40" href={href}>
      <span aria-hidden className="text-muted-foreground">{icon}</span>
      <span className="flex flex-col">
        <span className="text-2xl font-bold tabular-nums">{value}</span>
        <span className="text-xs text-muted-foreground">{label}{sub && <span className="block">{sub}</span>}</span>
      </span>
    </Link>
  );
}

export default async function LearningOverviewPage() {
  const access = await learningAccess();
  if (!access.questions) redirect(ROUTES.LEARNING_MISTAKES);
  const o = await getQuestionsOverview();
  const q = (state: string) => `${ROUTES.LEARNING_QUESTIONS}?state=${state}`;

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
      <div className="grid gap-4 lg:grid-cols-[16rem_1fr]">
        <section aria-labelledby="ready" className="card-base flex flex-col gap-3 p-5">
          <h2 className="text-sm text-muted-foreground" id="ready">Overall readiness</h2>
          <span className="text-4xl font-bold tabular-nums">{o.readiness}%</span>
          <MasteryBar label="Overall readiness" value={o.readiness} />
          <p className="text-xs text-muted-foreground">Average mastery across all {o.total} questions.</p>
        </section>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <Stat href={ROUTES.LEARNING_QUESTIONS} icon={<CircleHelp className="size-5" />} label="Questions" sub={o.added_this_week ? `+${o.added_this_week} this week` : undefined} value={o.total} />
          <Stat href={q("due")} icon={<CalendarClock className="size-5" />} label="Due to revise" value={o.due} />
          <Stat href={q("weak")} icon={<TriangleAlert className="size-5" />} label="Weak" value={o.weak} />
          <Stat href={q("mastered")} icon={<CheckCircle2 className="size-5" />} label="Mastered" sub={`${o.attempted} attempted`} value={o.mastered} />
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <section aria-labelledby="perf" className="card-base p-5">
          <h2 className="mb-4 font-semibold" id="perf">By concept</h2>
          <ul className="flex flex-col gap-3">
            {o.topics.slice(0, 10).map((t) => <TopicRow concept={t.concept} key={t.concept} mastery={t.mastery} sub={`${t.attempted}/${t.total} attempted${t.weak ? ` · ${t.weak} weak` : ""}`} />)}
          </ul>
          {o.topics.length > 10 && <Link className="mt-3 inline-block text-sm text-primary hover:underline" href={ROUTES.LEARNING_QUESTIONS}>All concepts</Link>}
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
