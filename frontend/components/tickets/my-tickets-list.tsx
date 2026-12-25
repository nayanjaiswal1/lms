"use client";

import Link from "next/link";
import { ArrowRight, UserCheck } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { TICKET_KIND } from "@/lib/constants";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import ROUTES from "@/lib/routes";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import type { Ticket } from "@/lib/server/tickets";
import { loadMoreMyTicketsAction } from "@/lib/tickets/actions";
import { TICKET_STATUS_VARIANT, categoryLabel, formatDate } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { humanizeKey } from "@/lib/humanize";

export function MyTicketsList({ page }: { page: Page<Ticket> }) {
  const { items: tickets, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreMyTicketsAction);

  return (
    <>
      <div className="flex flex-col gap-3">
        {tickets.map((t) =>
          t.kind === TICKET_KIND.MENTORSHIP ? (
            <LastOpenedItem as="div" id={t.id} key={t.id} scope={LAST_OPENED_SCOPE.TICKETS}>
            <Link className="card-interactive flex items-center gap-4 p-4" href={ROUTES.mentoringTicketChat(t.id)}>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-semibold">Mentor request</p>
                <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                  <Badge variant={TICKET_STATUS_VARIANT[t.status]}>{humanizeKey(t.status)}</Badge>
                  <span className="text-xs text-muted-foreground">
                    <UserCheck aria-hidden className="me-1 inline h-3 w-3" />
                    Mentorship
                  </span>
                  <span className="text-xs text-muted-foreground">· Opened {formatDate(t.created_at)}</span>
                </div>
              </div>
              <ArrowRight aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
            </Link>
          </LastOpenedItem>
          ) : (
            <LastOpenedItem as="div" id={t.id} key={t.id} scope={LAST_OPENED_SCOPE.TICKETS}>
            <Link className="card-interactive flex items-center gap-4 p-4" href={`${ROUTES.SUPPORT}?ticket=${t.id}`}>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-semibold">{t.subject}</p>
                <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                  <Badge variant={TICKET_STATUS_VARIANT[t.status]}>{humanizeKey(t.status)}</Badge>
                  <span className="text-xs text-muted-foreground">{categoryLabel(t.category ?? "other")}</span>
                  <span className="text-xs text-muted-foreground">· Opened {formatDate(t.created_at)}</span>
                </div>
              </div>
              <ArrowRight aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
            </Link>
          </LastOpenedItem>
          ),
        )}
      </div>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
