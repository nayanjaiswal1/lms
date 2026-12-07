import Link from "next/link";
import { Sparkles } from "lucide-react";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { PrepTabs } from "@/components/interview-bank/prep-tabs";
import { ImportanceBadge, StatusBadge, TopicRow } from "@/components/interview-bank/bits";
import { getBankOverview, listBankQuestions } from "@/lib/server/interview-bank";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Weak Areas" };

const WEAK_TOPIC_BELOW = 80;

export default async function WeakAreasPage() {
  const [o, revision] = await Promise.all([getBankOverview(), listBankQuestions({ status: "needs_revision", limit: 100 })]);
  const weak = o.topics.filter((t) => t.total > 0 && t.mastery < WEAK_TOPIC_BELOW).sort((a, b) => a.mastery - b.mastery);

  return (
    <main className="page-container">
      <PrepTabs />
      <PageHeader description="Topics and questions you keep struggling with, weakest first." title="Weak Areas" />
      {weak.length === 0 && revision.questions.length === 0 ? (
        <EmptyState icon={<Sparkles />} title="No weak areas yet">
          Attempt questions in the bank (or with Claude) and the topics you struggle with show up here.
        </EmptyState>
      ) : (
        <div className="grid gap-6 lg:grid-cols-2">
          <section aria-labelledby="wt" className="card-base p-5">
            <h2 className="mb-4 font-semibold" id="wt">Weakest topics</h2>
            <ul className="flex flex-col gap-3">
              {weak.map((t) => (
                <TopicRow key={t.topic} mastery={t.mastery} sub={`${t.total - t.attempted} unattempted · ${t.needs_revision} to revise`} topic={t.topic} />
              ))}
            </ul>
          </section>
          <section aria-labelledby="nr" className="card-base p-5">
            <h2 className="mb-4 font-semibold" id="nr">Needs revision ({revision.questions.length}{revision.has_more ? "+" : ""})</h2>
            <ul className="flex flex-col divide-y">
              {revision.questions.map((q) => (
                <li key={q.id}>
                  <Link className="flex items-start justify-between gap-3 py-2.5 hover:text-primary" href={ROUTES.bankQuestion(q.id)}>
                    <span className="min-w-0">
                      <span className="line-clamp-2 text-sm font-medium">{q.title}</span>
                      <span className="text-xs text-muted-foreground">{q.topic} · {q.attempt_count} attempts · {q.mastery}%</span>
                    </span>
                    <span className="flex shrink-0 flex-col items-end gap-1">
                      <ImportanceBadge importance={q.importance} />
                      <StatusBadge status={q.status} />
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        </div>
      )}
    </main>
  );
}
