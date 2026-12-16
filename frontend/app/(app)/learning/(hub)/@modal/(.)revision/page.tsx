import { Brain } from "lucide-react";

import { RouteModal } from "@/components/learning/route-modal";
import { RevisionContent } from "@/app/(app)/learning/revision/revision-content";

export default function RevisionModal() {
  return (
    <RouteModal description="Recall each card, then rate how well you remembered it." icon={Brain} title="Revision">
      <RevisionContent />
    </RouteModal>
  );
}
