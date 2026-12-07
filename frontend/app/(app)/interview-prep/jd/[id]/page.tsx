import Link from "next/link";
import { ArrowLeft, CheckCircle2, PlusCircle } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@nayanjaiswal1/kit/ui/tabs";
import { PrepTabs } from "@/components/interview-bank/prep-tabs";
import { ImportanceBadge, MasteryBar, StatusBadge, TopicRow } from "@/components/interview-bank/bits";
import { getJDAnalysis } from "@/lib/server/interview-bank";
import type { AnalysisDetail } from "@/lib/interview-bank/types";
import ROUTES from "@/lib/routes";

export const metadata = { title: "JD Analysis" };

function QuestionList({ items }: { items: AnalysisDetail["questions"] }) {
  if (items.length === 0) return <p className="text-sm text-muted-foreground">Nothing here.</p>;
  return (
    <ul className="card-base divide-y">
      {items.map((q) => (
        <li key={q.id}>
          <Link className="flex flex-col gap-2 p-3 hover:bg-muted/50 sm:flex-row sm:items-center sm:justify-between" href={ROUTES.bankQuestion(q.id)}>
            <span className="text-sm">{q.title}</span>
            <span className="flex shrink-0 flex-wrap gap-2 text-xs">
              <span className="rounded-md bg-muted px-2 py-0.5">{q.topic}</span>
              <StatusBadge status={q.status} />
              <ImportanceBadge importance={q.importance} />
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

export default async function JDAnalysisPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const a = await getJDAnalysis(id);
  const plan = a.questions.filter((q) => q.status !== "mastered");

  return (
    <main className="page-container">
      <PrepTabs />
      <div className="mb-6 flex items-start gap-3">
        <Link aria-label="Back to JD preparation" className="mt-1 text-muted-foreground hover:text-foreground" href={ROUTES.JD_PREP}>
          <ArrowLeft className="h-5 w-5" />
        </Link>
        <div>
          <h1 className="page-title">{a.title}{a.company && ` at ${a.company}`}</h1>
          <p className="text-sm text-muted-foreground">Analyzed {new Date(a.created_at).toLocaleDateString()}</p>
        </div>
      </div>

      <Tabs defaultValue="overview">
        <TabsList className="flex-wrap">
          <TabsTrigger value="overview">Overview</TabsTrigger>
          <TabsTrigger value="matched">Matched ({a.matched})</TabsTrigger>
          <TabsTrigger value="missing">Missing ({a.created})</TabsTrigger>
          <TabsTrigger value="plan">Preparation plan ({plan.length})</TabsTrigger>
          <TabsTrigger value="jd">JD</TabsTrigger>
        </TabsList>

        <TabsContent className="mt-4 flex flex-col gap-6" value="overview">
          <div className="grid gap-4 sm:grid-cols-3">
            <div className="card-base flex flex-col gap-2 p-5">
              <span className="text-sm text-muted-foreground">JD readiness</span>
              <span className="text-3xl font-bold tabular-nums">{a.readiness}%</span>
              <MasteryBar label="JD readiness" value={a.readiness} />
            </div>
            <div className="card-base flex items-center gap-3 p-5">
              <CheckCircle2 aria-hidden className="h-6 w-6 text-success" />
              <div><p className="text-2xl font-bold tabular-nums">{a.matched}</p><p className="text-sm text-muted-foreground">Already in your bank</p></div>
            </div>
            <div className="card-base flex items-center gap-3 p-5">
              <PlusCircle aria-hidden className="h-6 w-6 text-warning" />
              <div><p className="text-2xl font-bold tabular-nums">{a.created}</p><p className="text-sm text-muted-foreground">Missing, now added</p></div>
            </div>
          </div>
          <div className="grid gap-6 lg:grid-cols-2">
            <section aria-labelledby="cov" className="card-base p-5">
              <h2 className="mb-4 font-semibold" id="cov">Topic coverage</h2>
              <ul className="flex flex-col gap-3">
                {a.topics.map((t) => <TopicRow key={t.topic} mastery={t.mastery} topic={t.topic} />)}
              </ul>
            </section>
            <section aria-labelledby="gaps" className="card-base p-5">
              <h2 className="mb-4 font-semibold" id="gaps">Key gaps</h2>
              {a.gaps.length === 0 ? (
                <p className="text-sm text-muted-foreground">No gaps: every topic is at 80%+.</p>
              ) : (
                <ul className="flex flex-col gap-3">
                  {a.gaps.map((g) => (
                    <li className="flex items-start justify-between gap-3" key={g.topic}>
                      <span>
                        <span className="block text-sm font-medium">{g.topic}</span>
                        <span className="text-xs text-muted-foreground">{g.coverage}% coverage · {g.missing} not attempted</span>
                      </span>
                      <ImportanceBadge importance={g.importance} />
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </div>
        </TabsContent>
        <TabsContent className="mt-4" value="matched"><QuestionList items={a.questions.filter((q) => q.kind === "matched")} /></TabsContent>
        <TabsContent className="mt-4" value="missing"><QuestionList items={a.questions.filter((q) => q.kind === "created")} /></TabsContent>
        <TabsContent className="mt-4" value="plan"><QuestionList items={plan} /></TabsContent>
        <TabsContent className="card-base mt-4 p-5" value="jd"><p className="whitespace-pre-wrap text-sm">{a.jd_text}</p></TabsContent>
      </Tabs>
    </main>
  );
}
