import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { Brain, Target } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";

import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import { RouteTabs } from "@/components/layout/route-tabs";
import { ReopenRevision } from "./_components/reopen-revision";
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
    ...(access.questions
      ? [{ label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, also: ["/learning/questions", ROUTES.LEARNING_JD, ROUTES.HIGHLIGHTS] }]
      : [{ label: "Highlights", href: ROUTES.HIGHLIGHTS }]),
    ...(canRevise && !access.questions ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP }] : []),
  ];
  return (
    <div className="page-container">
      <Suspense>
        <ReopenRevision />
      </Suspense>
      <PageHeader
        description="Your questions, mistakes, revision and notes in one place."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      >
        {canRevise ? (
          <Button asChild className="shrink-0">
            <Link href={ROUTES.REVIEW}>
              <Brain aria-hidden className="size-4" />
              Start revision
            </Link>
          </Button>
        ) : null}
      </PageHeader>
      <RouteTabs
        tabs={tabs}
        trailing={
          <Suspense>
            <NotebookViewSwitch />
          </Suspense>
        }
      />
      {children}
    </div>
  );
}
