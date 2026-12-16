import { ACCESS } from "@/lib/auth/permission-codes";
import { NotebookSidebar } from "@/components/learning/notebook/notebook-sidebar";
import { Suspense } from "react";
import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import { getConcepts } from "@/lib/server/concepts";
import { requireAnyPermission } from "@/lib/server/permissions";
import { learningAccess } from "@/lib/server/questions";

export default async function SubjectsLayout({ children }: { children: React.ReactNode }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  const viewSwitch = (
    <Suspense>
      <NotebookViewSwitch />
    </Suspense>
  );
  if (!(await learningAccess()).knowledge) {
    return (
      <div className="flex min-w-0 flex-col gap-4">
        {viewSwitch}
        {children}
      </div>
    );
  }
  const concepts = await getConcepts();
  return (
    <div className="grid gap-6 lg:grid-cols-[16rem_minmax(0,1fr)]">
      <aside className="min-w-0 lg:sticky lg:top-4 lg:self-start">
        <NotebookSidebar concepts={concepts} />
      </aside>
      <div className="flex min-w-0 flex-col gap-4">
        {viewSwitch}
        {children}
      </div>
    </div>
  );
}
