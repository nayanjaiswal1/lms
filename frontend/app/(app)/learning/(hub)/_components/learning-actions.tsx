import Link from "next/link";
import { Brain, LayoutDashboard } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";

import ROUTES from "@/lib/routes";

/** Overview and Start revision, for the header when there is no activity bar. */
export function LearningActions({ overview, canRevise }: { overview: boolean; canRevise: boolean }) {
  return (
    <div className="flex shrink-0 items-center gap-2">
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
