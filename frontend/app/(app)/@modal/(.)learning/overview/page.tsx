import { LayoutDashboard, X } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DialogClose, DialogDescription, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { LearningModal } from "@/app/(app)/learning/learning-modal";
import { OverviewContent } from "@/app/(app)/learning/overview/overview-content";

export default function OverviewModalPage() {
  return (
    <LearningModal>
      <header className="flex items-center gap-3 border-b px-4 py-3 sm:px-6 sm:py-4">
        <LayoutDashboard aria-hidden className="size-5 shrink-0 text-primary" />
        <div className="min-w-0 flex-1">
          <DialogTitle className="text-lg font-semibold leading-tight">Overview</DialogTitle>
          <DialogDescription className="truncate text-sm text-muted-foreground">Readiness, what is due and how you learn.</DialogDescription>
        </div>
        <DialogClose asChild>
          <Button aria-label="Close overview" className="shrink-0" size="icon" variant="ghost">
            <X aria-hidden className="size-4" />
          </Button>
        </DialogClose>
      </header>
      <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto overscroll-contain px-4 py-5 sm:px-6">
        <OverviewContent />
      </div>
    </LearningModal>
  );
}
