"use client";

import { useRouter } from "next/navigation";
import { Dialog, DialogContent } from "@nayanjaiswal1/kit/ui/dialog";

// Route modal for My learning (revision, overview). Closing goes back to the page it opened over.
export function LearningModal({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  return (
    <Dialog defaultOpen onOpenChange={(open) => !open && router.back()}>
      <DialogContent className="modal-responsive flex max-w-3xl flex-col gap-0 overflow-hidden p-0 sm:max-h-[88dvh]" showClose={false}>
        {children}
      </DialogContent>
    </Dialog>
  );
}
