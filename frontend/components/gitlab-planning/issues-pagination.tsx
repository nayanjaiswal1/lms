import { ChevronLeft, ChevronRight } from "lucide-react";
import type { AeIssuesPage } from "@/lib/server/gitlab-planning";
import { cn } from "@/lib/utils";

import { Button } from "@nayanjaiswal1/kit/ui/button";
interface IssuesPaginationProps {
  pagination: AeIssuesPage["pagination"];
  shown: number;
}

const PAGE_BTN = "m-label-md flex h-8 min-w-8 items-center justify-center rounded-lg px-2 transition-colors";

export function IssuesPagination({ pagination, shown }: IssuesPaginationProps) {
  const { from, total, pages, current } = pagination;

  return (
    <footer className="flex flex-col items-center justify-between gap-2 py-2 sm:flex-row">
      <p className="m-body-sm text-muted-foreground">
        Showing <span className="font-semibold text-foreground">{shown ? `${from} - ${from + shown - 1}` : "0"}</span> of{" "}
        <span className="font-semibold text-foreground">{total}</span> open issues
      </p>
      <nav aria-label="Pagination" className="flex items-center gap-1">
        <Button disabled className={cn(PAGE_BTN, "gap-0.5 text-muted-foreground disabled:opacity-40")} type="button" variant="unstyled">
          <ChevronLeft aria-hidden className="size-4" />
          <span>Prev</span>
        </Button>
        {pages.map((p, i) =>
          p === "…" ? (
            <span className="px-1 text-muted-foreground" key={`gap-${i}`}>…</span>
          ) : (
            <Button aria-current={p === current ? "page" : undefined}
              className={cn(PAGE_BTN, p === current ? "bg-primary text-(--m-sc-lowest)" : "text-foreground hover:bg-muted")}
              key={p}
              type="button"
              variant="unstyled"
            >
              {p}
            </Button>
          ),
        )}
        <Button className={cn(PAGE_BTN, "gap-0.5 bg-card text-foreground shadow-card hover:bg-muted")} type="button" variant="unstyled">
          <span>Next</span>
          <ChevronRight aria-hidden className="size-4" />
        </Button>
      </nav>
    </footer>
  );
}
