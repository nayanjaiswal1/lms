import type { Metadata } from "next";
import { Suspense } from "react";
import { Target } from "lucide-react";

import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { learningAccess } from "@/lib/server/questions";
import { getMyPermissions } from "@/lib/server/permissions";

export const metadata: Metadata = { title: "My learning" };

export default async function LearningLayout({ children }: { children: React.ReactNode }) {
  const [access, perms] = await Promise.all([learningAccess(), getMyPermissions()]);
  const canRevise = perms.includes(PERMISSIONS.CONTENT.SRS);
  const tabs = [
    ...(access.questions
      ? [{ label: "Overview", href: ROUTES.LEARNING, exact: true, also: [ROUTES.LEARNING_MISTAKES, ROUTES.WEEKLY_RECAP] }]
      : [{ label: "Mistakes", href: ROUTES.LEARNING_MISTAKES }]),
    ...(canRevise ? [{ label: "Revision", href: ROUTES.REVIEW }] : []),
    ...(access.questions
      ? [{ label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, also: ["/learning/questions", ROUTES.LEARNING_JD, ROUTES.HIGHLIGHTS] }]
      : [{ label: "Highlights", href: ROUTES.HIGHLIGHTS }]),
    ...(canRevise && !access.questions ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP }] : []),
  ];
  return (
    <main className="page-container">
      <PageHeader
        description="Your questions, mistakes, revision and notes in one place."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      />
      <RouteTabs
        tabs={tabs}
        trailing={
          <Suspense>
            <NotebookViewSwitch />
          </Suspense>
        }
      />
      {children}
    </main>
  );
}
