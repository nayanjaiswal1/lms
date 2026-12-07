import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { ConceptQuestions } from "@/components/questions/concept-questions";
import { ConceptRail } from "@/components/learning/notebook/concept-rail";
import { SectionEditor } from "@/components/learning/notebook/section-editor";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { getConcept, getNotebookPrefs } from "@/lib/server/concepts";
import { routeParam } from "@/lib/learning/notebook";
import { requireAccess } from "@/lib/server/features";
import { requireAnyPermission } from "@/lib/server/permissions";

export default async function ConceptPage({ params }: { params: Promise<{ subject: string; concept: string }> }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireAccess(FEATURES.KNOWLEDGE_MEMORY);
  const concept = routeParam((await params).concept);
  const [detail, prefs] = await Promise.all([getConcept(concept), getNotebookPrefs()]);
  return (
    <>
      <PageHeader badge={<Badge variant="outline">{detail.status}</Badge>} description={detail.subject} title={detail.concept} />
      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_18rem]">
        <SectionEditor concept={detail.concept} saved={prefs} sections={detail.sections} />
        <div className="flex min-w-0 flex-col gap-4">
          <ConceptRail detail={detail} />
          <ConceptQuestions concept={detail.concept} />
        </div>
      </div>
    </>
  );
}
