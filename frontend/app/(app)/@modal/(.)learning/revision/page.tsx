import { RevisionContent } from "@/app/(app)/learning/revision/revision-content";
import { RevisionModal } from "@/app/(app)/learning/revision/revision-modal";

export default function RevisionModalPage() {
  return (
    <RevisionModal>
      <RevisionContent variant="modal" />
    </RevisionModal>
  );
}
