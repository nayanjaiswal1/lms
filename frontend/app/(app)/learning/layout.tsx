import type { Metadata } from "next";
import { Target } from "lucide-react";

import { LearningMain } from "./_components/learning-main";
import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getDuplicateCount } from "@/lib/server/dedupe";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";

export const metadata: Metadata = { title: "My learning" };

const TABS = [
  { label: "Weak spots", href: ROUTES.LEARNING, exact: true },
  { label: "Improving", href: ROUTES.LEARNING_IMPROVING },
  { label: "Mastered", href: ROUTES.LEARNING_RESOLVED },
  { label: "Highlights", href: ROUTES.HIGHLIGHTS },
];
const KNOWLEDGE_TABS = [
  { label: "Knowledge", href: ROUTES.LEARNING_KNOWLEDGE },
  { label: "Notebook", href: ROUTES.LEARNING_SUBJECTS },
];
const REVISION_TAB = { label: "Revision", href: ROUTES.REVIEW };
const RECAP_TAB = { label: "Weekly recap", href: ROUTES.WEEKLY_RECAP };

export default async function LearningLayout({ children }: { children: React.ReactNode }) {
  const { orgFeatures, entitlements } = await getFeatureConfig();
  const showKnowledge = orgFeatures.includes(FEATURES.KNOWLEDGE_MEMORY) && entitlements.includes(FEATURES.KNOWLEDGE_MEMORY);
  const permissions = await getMyPermissions();
  const canRevise = permissions.includes(PERMISSIONS.CONTENT.SRS);
  const canDedupe = permissions.includes(PERMISSIONS.CONTENT.ENTRIES) || permissions.includes(PERMISSIONS.CONTENT.PATHS);
  const duplicates = canDedupe ? await getDuplicateCount().catch(() => 0) : 0;
  const duplicatesTab = { label: duplicates > 0 ? `Duplicates (${duplicates})` : "Duplicates", href: ROUTES.LEARNING_DUPLICATES };
  const tabs = [
    ...TABS,
    ...(canRevise ? [REVISION_TAB] : []),
    ...(showKnowledge ? KNOWLEDGE_TABS : []),
    ...(canRevise ? [RECAP_TAB] : []),
    ...(canDedupe ? [duplicatesTab] : []),
  ];
  return (
    <LearningMain>
      <PageHeader
        description="Your weak spots, revision and saved notes in one place."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      />
      <RouteTabs tabs={tabs} />
      {children}
    </LearningMain>
  );
}
