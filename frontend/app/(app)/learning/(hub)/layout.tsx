import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { Brain, LayoutDashboard, Target } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";

import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import { RouteTabs } from "@/components/layout/route-tabs";
import { ReopenModal } from "./_components/reopen-modal";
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
    // The overview is a modal (icon next to Start revision), not a tab.
    ...(access.questions
      ? [{ label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, also: ["/learning/questions", ROUTES.LEARNING_JD, ROUTES.HIGHLIGHTS, ROUTES.LEARNING_MISTAKES, ROUTES.WEEKLY_RECAP] }]
      : [{ label: "Mistakes", href: ROUTES.LEARNING_MISTAKES }, { label: "Highlights", href: ROUTES.HIGHLIGHTS }]),
    ...(canRevise && !access.questions ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP }] : []),
  ];
  return (
    <div className="page-container">
      <Suspense>
        <ReopenModal />
      </Suspense>
      <PageHeader
        description="Your questions, mistakes, revision and notes in one place."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      >
        <div className="flex shrink-0 items-center gap-2">
          {access.questions ? (
            <Button aria-label="Open overview" asChild size="icon" title="Overview" variant="outline">
              <Link href={ROUTES.LEARNING_OVERVIEW}>
                <LayoutDashboard aria-hidden className="size-4" />
              </Link>
            </Button>
          ) : null}
          {canRevise ? (
            <Button asChild>
              <Link href={ROUTES.REVIEW}>
                <Brain aria-hidden className="size-4" />
                Start revision
              </Link>
            </Button>
          ) : null}
        </div>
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
      {children}
    </div>
  );
}
