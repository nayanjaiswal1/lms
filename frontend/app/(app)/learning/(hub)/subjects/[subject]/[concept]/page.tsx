import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { OpenTab } from "@/components/learning/notebook/open-tab";
import ROUTES from "@/lib/routes";
import { PointList } from "@/components/learning/notebook/point-list";
import { ConceptRail } from "@/components/learning/notebook/concept-rail";
import { SectionEditor } from "@/components/learning/notebook/section-editor";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { getConcept, getNotebookPrefs } from "@/lib/server/concepts";
import { routeParam } from "@/lib/learning/notebook";
import { requireAccess } from "@/lib/server/features";
import { requireAnyPermission } from "@/lib/server/permissions";

export async function generateMetadata({ params }: { params: Promise<{ subject: string; concept: string }> }) {
  return { title: routeParam((await params).concept) };
}

export default async function ConceptPage({ params }: { params: Promise<{ subject: string; concept: string }> }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireAccess(FEATURES.KNOWLEDGE_MEMORY);
  const concept = routeParam((await params).concept);
  const [detail, prefs] = await Promise.all([getConcept(concept), getNotebookPrefs()]);
  return (
    <>
      <OpenTab href={ROUTES.learningConcept(detail.subject, detail.concept)} title={detail.label || detail.concept} />
      <PageHeader badge={<Badge variant="outline">{detail.status}</Badge>} description={detail.subject} title={detail.label || detail.concept} />
      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_18rem]">
        <div className="flex min-w-0 flex-col gap-4">
          <SectionEditor concept={detail.concept} saved={prefs} sections={detail.sections} />
          <section aria-labelledby="pts" className="flex flex-col gap-2">
            <h2 className="section-title" id="pts">Questions and points</h2>
            <PointList points={detail.points} />
          </section>
        </div>
        <div className="flex min-w-0 flex-col gap-4">
          <ConceptRail detail={detail} />
        </div>
      </div>
    </>
  );
}
