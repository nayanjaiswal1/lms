import { LayoutDashboard } from "lucide-react";

import { RouteModal } from "@/components/learning/route-modal";
import { OverviewContent } from "@/app/(app)/learning/(hub)/overview/overview-content";

export default function OverviewModal() {
  return (
    <RouteModal description="Readiness, weak spots and what to practise next." icon={LayoutDashboard} title="Overview" wide>
      <OverviewContent />
    </RouteModal>
  );
}
