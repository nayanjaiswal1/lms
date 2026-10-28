import Link from "next/link";
import { Brain } from "lucide-react";

import { Button } from "@/components/ui/button";
import { SRS_MINUTES_PER_CARD } from "@/lib/constants";
import ROUTES from "@/lib/routes";

interface DashboardReviewWidgetProps {
  dueCount: number;
  strugglingCount: number;
}

// Launcher only: the one revision player lives at /review.
export function DashboardReviewWidget({ dueCount, strugglingCount }: DashboardReviewWidgetProps) {
  const parts =
    dueCount > 0
      ? [
          `${dueCount} due`,
          `~${Math.max(1, Math.round(dueCount * SRS_MINUTES_PER_CARD))} min`,
          ...(strugglingCount > 0 ? [`${strugglingCount} struggling`] : []),
        ]
      : ["You're all caught up"];

  return (
    <section className="card-base flex items-center gap-4 p-5">
      <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10">
        <Brain aria-hidden className="h-5 w-5 text-primary" />
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-sm font-semibold">Revision</p>
        <p className="text-xs text-muted-foreground">{parts.join(" · ")}</p>
      </div>
      {dueCount > 0 && (
        <Button asChild size="sm">
          <Link href={ROUTES.REVIEW}>Start revision</Link>
        </Button>
      )}
    </section>
  );
}
