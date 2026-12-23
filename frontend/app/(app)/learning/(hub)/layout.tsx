import type { Metadata } from "next";
import { Suspense } from "react";
import { Target } from "lucide-react";

import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import { RouteTabs } from "@/components/layout/route-tabs";
import { ReopenModal } from "./_components/reopen-modal";
import { LearningActions } from "./_components/learning-actions";
import { EditorTabs } from "@/components/learning/notebook/editor-tabs";
import { ActivityBar } from "@/components/learning/notebook/activity-bar";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { learningAccess } from "@/lib/server/questions";
import { getMyPermissions } from "@/lib/server/permissions";
import { getCurrentUser } from "@/lib/server/auth";
import { NotebookSidebar } from "@/components/learning/notebook/notebook-sidebar";
import { getConcepts, getNotebookPrefs } from "@/lib/server/concepts";

export const metadata: Metadata = { title: "My learning" };

export default async function LearningLayout({ children }: { children: React.ReactNode }) {
  const [access, perms, user] = await Promise.all([learningAccess(), getMyPermissions(), getCurrentUser()]);
  const [concepts, prefs] = access.knowledge ? await Promise.all([getConcepts(), getNotebookPrefs()]) : [null, null];
  const canRevise = perms.includes(PERMISSIONS.CONTENT.SRS);
  const tabs = [
    // The overview is a modal (icon next to Start revision), not a tab.
    ...(access.questions
      ? [{ label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, also: ["/learning/questions", ROUTES.LEARNING_JD, ROUTES.HIGHLIGHTS, ROUTES.LEARNING_MISTAKES, ROUTES.WEEKLY_RECAP] }]
      : [{ label: "Mistakes", href: ROUTES.LEARNING_MISTAKES }, { label: "Highlights", href: ROUTES.HIGHLIGHTS }]),
    ...(canRevise && !access.questions ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP }] : []),
  ];
  // With the knowledge notebook, the topic explorer docks at the top-left (VS Code style) and the page runs full width.
  const explorer = concepts && prefs ? <NotebookSidebar concepts={concepts} saved={prefs} /> : null;
  const header = (
    <>
      <PageHeader
        description="Your questions, mistakes, revision and notes in one place."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      >
        {!explorer && <LearningActions canRevise={canRevise} overview={access.questions} />}
      </PageHeader>
      {/* One tab is no navigation: show only the view switch then. */}
      {tabs.length > 1 ? (
        <RouteTabs
          tabs={tabs}
          trailing={
            <Suspense>
              <NotebookViewSwitch />
            </Suspense>
          }
        />
      ) : (
        <div className="mb-4 flex justify-end">
          <Suspense>
            <NotebookViewSwitch />
          </Suspense>
        </div>
      )}
    </>
  );
  const page = (
    <>
      <Suspense>
        <ReopenModal />
      </Suspense>
      {explorer ? <h1 className="sr-only">My learning</h1> : header}
      {children}
    </>
  );
  if (!explorer) return <div className="page-container">{page}</div>;
  return (
    <div className="lg:-my-8 lg:-ml-8 lg:flex lg:items-start">
      <aside className="mb-6 flex min-w-0 flex-col lg:w-80 lg:shrink-0 lg:sticky lg:top-[calc(var(--header-height)+env(safe-area-inset-top))] lg:mb-0 lg:h-[calc(100dvh-var(--header-height)-env(safe-area-inset-top))] lg:self-start">
        <div className="flex min-h-0 flex-1 flex-col lg:flex-row">
          <Suspense>
            <ActivityBar canRevise={canRevise} user={user} />
          </Suspense>
          <div className="min-h-0 min-w-0 flex-1">{explorer}</div>
        </div>
      </aside>
      <div className="min-w-0 lg:flex-1 lg:py-8 lg:pl-8">
        <Suspense>
          <EditorTabs />
        </Suspense>
        {page}
      </div>
    </div>
  );
}
