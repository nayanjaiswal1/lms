import { formatDate } from "@/lib/tickets/format";
import Link from "next/link";
import { redirect } from "next/navigation";
import { CheckCircle2, PlusCircle } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@nayanjaiswal1/kit/ui/tabs";
import { ImportanceBadge, MasteryBar, QuestionLink, TopicRow } from "@/components/questions/bits";
import { JDShell } from "@/components/questions/jd-shell";
import { getJDAnalysis, learningAccess, listJDAnalyses } from "@/lib/server/questions";
import type { AnalysisDetail } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";

export const metadata = { title: "JD Preparation" };

function QuestionList({ items }: { items: AnalysisDetail["questions"] }) {
  if (items.length === 0) return <p className="text-sm text-muted-foreground">Nothing here.</p>;
  return <ul className="card-base flex flex-col divide-y px-4">{items.map((q) => <QuestionLink key={q.id} q={q} />)}</ul>;
}

export default async function JDAnalysisPage({ params }: { params: Promise<{ id: string }> }) {
  const access = await learningAccess();
  if (!access.questions) redirect(`${ROUTES.UNAVAILABLE}?reason=permission`);
  const { id } = await params;
  const [a, analyses] = await Promise.all([getJDAnalysis(id), listJDAnalyses()]);
  const plan = a.questions.filter((q) => q.mastery < 75);
  const matched = a.questions.filter((q) => q.kind === "matched");
  const missing = a.questions.filter((q) => q.kind === "created");

  return (
    <JDShell active={a.id} ai={access.ai} analyses={analyses}>
      <div className="mb-4">
        <h2 className="text-xl font-semibold">{a.title}{a.company && ` at ${a.company}`}</h2>
        <p className="text-sm text-muted-foreground">Analyzed {formatDate(a.created_at)}</p>
      </div>

      <div className="mb-6 grid gap-4 sm:grid-cols-3">
        <div className="card-base flex flex-col gap-2 p-5">
          <span className="text-sm text-muted-foreground">JD readiness</span>
          <span className="text-3xl font-bold tabular-nums">{a.readiness}%</span>
          <MasteryBar label="JD readiness" value={a.readiness} />
        </div>
        <div className="card-base flex items-center gap-3 p-5">
          <CheckCircle2 aria-hidden className="h-6 w-6 text-success" />
          <div><p className="text-2xl font-bold tabular-nums">{a.matched}</p><p className="text-sm text-muted-foreground">Already in your questions</p></div>
        </div>
        <div className="card-base flex items-center gap-3 p-5">
          <PlusCircle aria-hidden className="h-6 w-6 text-warning" />
          <div><p className="text-2xl font-bold tabular-nums">{a.created}</p><p className="text-sm text-muted-foreground">Missing, now added</p></div>
        </div>
      </div>

      <div className="mb-6 grid gap-6 xl:grid-cols-2">
        <section aria-labelledby="cov" className="card-base p-5">
          <h3 className="mb-4 font-semibold" id="cov">Concept coverage</h3>
          <ul className="flex flex-col gap-3">{a.topics.map((t) => <TopicRow concept={t.concept} key={t.concept} mastery={t.mastery} />)}</ul>
        </section>
        <section aria-labelledby="gaps" className="card-base p-5">
          <h3 className="mb-4 font-semibold" id="gaps">Key gaps</h3>
          {a.gaps.length === 0 ? (
            <p className="text-sm text-muted-foreground">No gaps: every concept is at 75%+.</p>
          ) : (
            <ul className="flex flex-col gap-3">
              {a.gaps.map((g) => (
                <li key={g.concept}>
                  <Link className="flex items-start justify-between gap-3 hover:text-primary" href={`${ROUTES.LEARNING_SUBJECTS}?topic=${encodeURIComponent(g.concept)}`}>
                    <span>
                      <span className="block text-sm font-medium">{g.concept}</span>
                      <span className="text-xs text-muted-foreground">{g.coverage}% coverage · {g.missing} not attempted</span>
                    </span>
                    <ImportanceBadge importance={g.importance} />
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      <Tabs defaultValue="plan">
        <TabsList className="flex-wrap">
          <TabsTrigger value="plan">To prepare ({plan.length})</TabsTrigger>
          <TabsTrigger value="matched">Matched ({matched.length})</TabsTrigger>
          <TabsTrigger value="missing">Added ({missing.length})</TabsTrigger>
          <TabsTrigger value="jd">Job description</TabsTrigger>
        </TabsList>
        <TabsContent className="mt-4" value="plan"><QuestionList items={plan} /></TabsContent>
        <TabsContent className="mt-4" value="matched"><QuestionList items={matched} /></TabsContent>
        <TabsContent className="mt-4" value="missing"><QuestionList items={missing} /></TabsContent>
        <TabsContent className="card-base mt-4 p-5" value="jd"><p className="whitespace-pre-wrap text-sm">{a.jd_text}</p></TabsContent>
      </Tabs>
    </JDShell>
  );
}
