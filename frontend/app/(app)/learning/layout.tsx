import type { Metadata } from "next";
import { Target } from "lucide-react";

import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@/components/shared/page-header";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "My learning" };

const TABS = [
  { label: "Weak spots", href: ROUTES.LEARNING, exact: true },
  { label: "Improving", href: ROUTES.LEARNING_IMPROVING },
  { label: "Mastered", href: ROUTES.LEARNING_RESOLVED },
];

export default function LearningLayout({ children }: { children: React.ReactNode }) {
  return (
    <main className="page-container-sm">
      <PageHeader
        description="Your mistakes from paths, lessons and chats with Claude, grouped by kind."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      />
      <RouteTabs tabs={TABS} />
      {children}
    </main>
  );
}
