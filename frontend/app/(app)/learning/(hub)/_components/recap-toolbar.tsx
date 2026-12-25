import type { ReactNode } from "react";
import Link from "next/link";
import { ChevronLeft, ChevronRight, Download } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import ROUTES from "@/lib/routes";

interface RecapToolbarProps {
  period: "week" | "month";
  current: string;
  previous: string;
  next: string;
  children: ReactNode;
}

export function RecapToolbar({ period, current, previous, next, children }: RecapToolbarProps) {
  const weekly = period === "week";
  const base = weekly ? ROUTES.WEEKLY_RECAP : ROUTES.MONTHLY_RECAP;
  const href = (key: string) => `${base}?${period}=${key}`;
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <p className="text-sm text-muted-foreground">{children}</p>
      <div className="flex flex-wrap items-center gap-2">
        <Button asChild size="sm" variant="outline">
          <Link href={weekly ? ROUTES.MONTHLY_RECAP : ROUTES.WEEKLY_RECAP}>{weekly ? "See by month" : "See by week"}</Link>
        </Button>
        <Button asChild size="sm" variant="outline">
          <a download href={`/api/recap/export?${period}=${current}`}>
            <Download aria-hidden className="size-4" />
            Export CSV
          </a>
        </Button>
        <Button asChild size="icon" variant="outline">
          <Link aria-label={`Previous ${period}`} href={href(previous)}>
            <ChevronLeft aria-hidden className="size-4" />
          </Link>
        </Button>
        {next ? (
          <Button asChild size="icon" variant="outline">
            <Link aria-label={`Next ${period}`} href={href(next)}>
              <ChevronRight aria-hidden className="size-4" />
            </Link>
          </Button>
        ) : (
          <Button aria-label={`Next ${period}`} disabled size="icon" variant="outline">
            <ChevronRight aria-hidden className="size-4" />
          </Button>
        )}
      </div>
    </div>
  );
}
