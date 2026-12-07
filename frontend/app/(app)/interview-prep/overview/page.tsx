import Link from "next/link";
import { AlertCircle, CheckCircle2, Library, Sparkles, Trophy } from "lucide-react";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { StatCard } from "@nayanjaiswal1/kit/ui/stat-card";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PrepTabs } from "@/components/interview-bank/prep-tabs";
import { ImportanceBadge, MasteryBar, TopicRow } from "@/components/interview-bank/bits";
import { getBankOverview } from "@/lib/server/interview-bank";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Interview Preparation" };

export default async function OverviewPage() {
  const o = await getBankOverview();
  const coverage = o.total ? Math.round((o.attempted / o.total) * 100) : 0;

  return (
    <main className="page-container">
      <PrepTabs />
      <PageHeader description="Prepare, practice and track your interview readiness with Claude." title="Interview Preparation" />

      {o.total === 0 ? (
        <EmptyState
          action={
            <>
              <Button asChild><Link href={ROUTES.JD_PREP}>Analyze a job description</Link></Button>
              <Button asChild variant="outline"><Link href={ROUTES.INTERVIEW_QUESTIONS}>Add a question</Link></Button>
            </>
          }
          icon={<Library />}
          title="Your question bank is empty"
        >
          Talk through interview questions with Claude (MindForge connector) and they land here once, with every attempt.
          Or paste a JD to build a prep plan.
        </EmptyState>
      ) : (
        <div className="flex flex-col gap-6">
          <section aria-label="Overall readiness" className="card-base flex flex-col gap-2 p-5">
            <div className="flex items-baseline justify-between">
              <span className="text-sm text-muted-foreground">Overall readiness</span>
              <span className="text-3xl font-bold tabular-nums">{o.readiness}%</span>
            </div>
            <MasteryBar label="Overall readiness" value={o.readiness} />
          </section>

          <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
            <StatCard href={ROUTES.INTERVIEW_QUESTIONS} icon={Library} label="Unique questions" unit={`+${o.added_this_week} this week`} value={String(o.total)} />
            <StatCard icon={CheckCircle2} label="Attempted" unit={`${coverage}% coverage`} value={String(o.attempted)} />
            <StatCard href={`${ROUTES.INTERVIEW_QUESTIONS}?status=needs_revision`} highlighted={o.needs_revision > 0} icon={AlertCircle} label="Need revision" unit="score under 50" value={String(o.needs_revision)} />
            <StatCard icon={Trophy} label="Mastered topics" unit="80%+ mastery" value={String(o.mastered_topics)} />
          </div>

          <div className="grid gap-6 lg:grid-cols-2">
            <section aria-labelledby="perf" className="card-base p-5">
              <h2 className="mb-4 font-semibold" id="perf">Subject performance</h2>
              <ul className="flex flex-col gap-3">
                {o.topics.slice(0, 8).map((t) => (
                  <TopicRow key={t.topic} mastery={t.mastery} topic={t.topic} />
                ))}
              </ul>
            </section>

            <section aria-labelledby="prio" className="card-base p-5">
              <div className="mb-4 flex items-center justify-between">
                <h2 className="font-semibold" id="prio">Priority learning</h2>
                <Link className="text-sm text-primary hover:underline" href={ROUTES.WEAK_AREAS}>View all</Link>
              </div>
              {o.priority.length === 0 ? (
                <p className="flex items-center gap-2 text-sm text-muted-foreground"><Sparkles aria-hidden className="h-4 w-4" /> Everything is mastered.</p>
              ) : (
                <ul className="flex flex-col divide-y">
                  {o.priority.map((q) => (
                    <li key={q.id}>
                      <Link className="flex items-start justify-between gap-3 py-2.5 hover:text-primary" href={ROUTES.bankQuestion(q.id)}>
                        <span className="min-w-0">
                          <span className="line-clamp-2 text-sm font-medium">{q.title}</span>
                          <span className="text-xs text-muted-foreground">
                            {q.topic} · {q.attempt_count ? `${q.attempt_count} attempts · ${q.mastery}%` : "Not attempted"}
                          </span>
                        </span>
                        <ImportanceBadge importance={q.importance} />
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </div>
        </div>
      )}
    </main>
  );
}
