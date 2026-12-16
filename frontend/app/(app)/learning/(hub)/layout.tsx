import type { Metadata } from "next";
import Link from "next/link";
import { Brain, LayoutDashboard, Target } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { RouteTabs } from "@/components/layout/route-tabs";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { learningAccess } from "@/lib/server/questions";
import { getMyPermissions } from "@/lib/server/permissions";

export const metadata: Metadata = { title: "My learning" };

export default async function LearningLayout({ children, modal }: { children: React.ReactNode; modal: React.ReactNode }) {
  const [access, perms] = await Promise.all([learningAccess(), getMyPermissions()]);
  const canRevise = perms.includes(PERMISSIONS.CONTENT.SRS);
  const fallbackTabs = [
    { label: "Mistakes", href: ROUTES.LEARNING_MISTAKES },
    { label: "Highlights", href: ROUTES.HIGHLIGHTS },
    ...(canRevise ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP }] : []),
  ];
  return (
    <div className="page-container">
      <PageHeader
        description="Your questions, mistakes, revision and notes in one place."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      >
        <div className="flex shrink-0 flex-wrap gap-2">
          {access.questions ? (
            <Button asChild variant="outline">
              <Link href={ROUTES.LEARNING_OVERVIEW} scroll={false}>
                <LayoutDashboard aria-hidden className="size-4" />
                Overview
              </Link>
            </Button>
          ) : null}
          {canRevise ? (
            <Button asChild>
              <Link href={ROUTES.REVIEW} scroll={false}>
                <Brain aria-hidden className="size-4" />
                Start revision
              </Link>
            </Button>
          ) : null}
        </div>
      </PageHeader>
      {access.questions ? null : <RouteTabs tabs={fallbackTabs} />}
      {children}
      {modal}
    </div>
  );
}
