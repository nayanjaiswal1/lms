import { ACCESS } from "@/lib/auth/permission-codes";
import { NotebookSidebar } from "@/components/learning/notebook/notebook-sidebar";
import { getConcepts, getNotebookPrefs } from "@/lib/server/concepts";
import { requireAnyPermission } from "@/lib/server/permissions";
import { learningAccess } from "@/lib/server/questions";

export default async function SubjectsLayout({ children }: { children: React.ReactNode }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  if (!(await learningAccess()).knowledge) return children;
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
