import Link from "next/link";
import { Brain } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { SRS_MINUTES_PER_CARD } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import type { RevisionDue } from "@/app/(app)/dashboard/_components/learner/learner-data";
import { getI18n } from "@/lib/server/i18n";

interface DashboardReviewWidgetProps {
  dueCount: number;
  problems: RevisionDue[];
  strugglingCount: number;
}

export async function DashboardReviewWidget({ dueCount, problems, strugglingCount }: DashboardReviewWidgetProps) {
  const { t, plural } = await getI18n();
  const problemsCount = problems.reduce((n, r) => n + r.count, 0);
  const hasWork = dueCount > 0 || problemsCount > 0;
  const [first, ...rest] = problems;
  const problemsLabel = `${plural({ one: "{count} problem", other: "{count} problems" }, problemsCount)} · ${first?.name}${rest.length > 0 ? ` ${t("+{count} more", { count: rest.length })}` : ""}`;
  const parts = hasWork
    ? [
        ...(dueCount > 0 ? [plural({ one: "{count} card", other: "{count} cards" }, dueCount), `~${t("{count} min", { count: Math.max(1, Math.round(dueCount * SRS_MINUTES_PER_CARD)) })}`] : []),
        ...(problemsCount > 0 ? [problemsLabel] : []),
        ...(strugglingCount > 0 ? [t("{count} struggling", { count: strugglingCount })] : []),
      ]
    : [t("You're all caught up")];

  return (
    <section className="card-base flex items-center gap-4 p-5">
      <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10">
        <Brain aria-hidden className="h-5 w-5 text-primary" />
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-sm font-semibold">{t("Revision")}</p>
        <p className="text-xs text-muted-foreground">{parts.join(" · ")}</p>
      </div>
      {hasWork && (
        <Button asChild size="sm">
          <Link href={ROUTES.REVIEW}>{t("Start revision")}</Link>
        </Button>
      )}
    </section>
  );
}
