import Link from "next/link";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { PrepTabs } from "@/components/interview-bank/prep-tabs";
import { JDForm } from "@/components/interview-bank/jd-form";
import { listJDAnalyses } from "@/lib/server/interview-bank";
import ROUTES from "@/lib/routes";

export const metadata = { title: "JD Preparation" };

export default async function JDPrepPage() {
  const analyses = await listJDAnalyses();
  return (
    <main className="page-container">
      <PrepTabs />
      <PageHeader
        description="Paste a job description: it is mapped onto your existing knowledge and turned into a preparation plan."
        title="JD Preparation"
      />
      <div className="grid gap-6 lg:grid-cols-[16rem_1fr]">
        <section aria-labelledby="mine">
          <h2 className="mb-3 text-sm font-semibold" id="mine">My JD analyses</h2>
          {analyses.length === 0 ? (
            <p className="text-sm text-muted-foreground">None yet.</p>
          ) : (
            <ul className="flex flex-col gap-1">
              {analyses.map((a) => (
                <li key={a.id}>
                  <Link className="block rounded-md px-3 py-2 hover:bg-muted" href={ROUTES.jdAnalysis(a.id)}>
                    <span className="block text-sm font-medium">{a.title}{a.company && ` · ${a.company}`}</span>
                    <span className="text-xs text-muted-foreground">{new Date(a.created_at).toLocaleDateString()}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
        <JDForm />
      </div>
    </main>
  );
}
