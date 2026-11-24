import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { ConceptRail } from "@/components/learning/notebook/concept-rail";
import { SectionEditor } from "@/components/learning/notebook/section-editor";
import { PageHeader } from "@/components/shared/page-header";
import { Badge } from "@/components/ui/badge";
import { getConcept, getNotebookPrefs } from "@/lib/server/concepts";
import { requireAccess } from "@/lib/server/features";
import { requireAnyPermission } from "@/lib/server/permissions";

/** One concept: its notes as editable blocks, with revision, mistakes and attempts beside (below on a phone). */
export default async function ConceptPage({ params }: { params: Promise<{ subject: string; concept: string }> }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireAccess(FEATURES.KNOWLEDGE_MEMORY);
  // Next already decoded the segment; decoding again would corrupt a key holding "%".
  const { concept } = await params;
  const [detail, prefs] = await Promise.all([getConcept(concept), getNotebookPrefs()]);
  return (
    <>
      <PageHeader badge={<Badge variant="outline">{detail.status}</Badge>} description={detail.subject} title={detail.concept} />
      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_18rem]">
        <SectionEditor concept={detail.concept} saved={prefs} sections={detail.sections} />
        <ConceptRail detail={detail} />
      </div>
    </>
  );
}
