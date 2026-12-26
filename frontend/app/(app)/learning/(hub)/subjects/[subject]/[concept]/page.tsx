import { StatusBadge } from "@/components/shared/status-badge";
import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { OpenTab } from "@/components/learning/notebook/open-tab";
import { DeletePageButton } from "@/components/learning/notebook/delete-page-button";
import ROUTES from "@/lib/routes";
import { PointList } from "@/components/learning/notebook/point-list";
import { ConceptRail } from "@/components/learning/notebook/concept-rail";
import { SectionEditor } from "@/components/learning/notebook/section-editor";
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
  const href = ROUTES.learningConcept(detail.subject, detail.concept);
  return (
    <>
      <OpenTab href={href} title={detail.label || detail.concept} />
      <div className="page-header">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="page-title">{detail.label || detail.concept}</h2>
            <StatusBadge status={detail.status} />
          </div>
          <p className="page-description">{detail.subject}</p>
        </div>
        <DeletePageButton href={href} topic={detail.concept} />
      </div>
      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_18rem]">
        <div className="flex min-w-0 flex-col gap-4">
          <SectionEditor concept={detail.concept} saved={prefs} sections={detail.sections} />
          <section aria-labelledby="pts" className="flex flex-col gap-2">
            <h3 className="section-title" id="pts">Questions and points</h3>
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
