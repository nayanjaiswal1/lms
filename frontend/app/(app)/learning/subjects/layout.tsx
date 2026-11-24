import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { NotebookSidebar } from "@/components/learning/notebook/notebook-sidebar";
import { getConcepts, getNotebookPrefs } from "@/lib/server/concepts";
import { requireAccess } from "@/lib/server/features";
import { requireAnyPermission } from "@/lib/server/permissions";

/** Sidebar of every concept beside the page; stacks on a phone. */
export default async function SubjectsLayout({ children }: { children: React.ReactNode }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireAccess(FEATURES.KNOWLEDGE_MEMORY);
  const [concepts, prefs] = await Promise.all([getConcepts(), getNotebookPrefs()]);
  return (
    <div className="grid gap-6 lg:grid-cols-[16rem_minmax(0,1fr)]">
      <aside className="min-w-0 lg:sticky lg:top-4 lg:self-start">
        <NotebookSidebar concepts={concepts} saved={prefs} />
      </aside>
      <div className="min-w-0">{children}</div>
    </div>
  );
}
