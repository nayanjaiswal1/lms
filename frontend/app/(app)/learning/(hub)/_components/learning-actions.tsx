import Link from "next/link";
import { Suspense } from "react";
import { Brain, LayoutDashboard } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";

import { NotebookViewSwitch } from "@/components/learning/notebook/notebook-view-switch";
import ROUTES from "@/lib/routes";

/** View switch, overview and Start revision: the right end of the learning toolbar. */
export function LearningActions({ overview, canRevise, viewSwitch = true }: { overview: boolean; canRevise: boolean; viewSwitch?: boolean }) {
  return (
    <div className="flex shrink-0 items-center gap-2">
      {viewSwitch && (
        <Suspense>
          <NotebookViewSwitch />
        </Suspense>
      )}
      {overview && (
        <Button aria-label="Open overview" asChild size="icon" title="Overview" variant="outline">
          <Link href={ROUTES.LEARNING_OVERVIEW}>
            <LayoutDashboard aria-hidden className="size-4" />
          </Link>
        </Button>
      )}
      {canRevise && (
        <Button asChild>
          <Link href={ROUTES.REVIEW}>
            <Brain aria-hidden className="size-4" />
            Start revision
          </Link>
        </Button>
      )}
    </div>
  );
}
