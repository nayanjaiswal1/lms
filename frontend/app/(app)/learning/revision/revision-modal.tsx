"use client";

import { useRouter } from "next/navigation";
import { Dialog, DialogContent, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";

// Closing goes back to the page the modal opened over.
export function RevisionModal({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  return (
    <Dialog defaultOpen onOpenChange={(open) => !open && router.back()}>
      <DialogContent className="modal-responsive flex max-w-3xl flex-col gap-6 overflow-y-auto sm:max-h-[90dvh]">
        <DialogTitle className="sr-only">Revision</DialogTitle>
        {children}
      </DialogContent>
    </Dialog>
  );
}
