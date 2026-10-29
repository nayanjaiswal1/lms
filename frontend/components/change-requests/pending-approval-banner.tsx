import { Hourglass } from "lucide-react";

import { CancelChangeRequestButton } from "@/components/change-requests/cancel-change-request-button";
import { summarizeChangeRequest, type ChangeRequest } from "@/lib/change-requests";
import { formatLastActive } from "@/lib/mentoring/format";

interface PendingApprovalBannerProps {
  orgId: string;
  requests: ChangeRequest[];
}

/** Lists the org's requests that are waiting on the platform team, each cancellable. */
export function PendingApprovalBanner({ orgId, requests }: PendingApprovalBannerProps) {
  if (requests.length === 0) return null;
  return (
    <section aria-label="Awaiting platform approval" className="card-base stack-sm p-4">
      <div className="flex items-center gap-2">
        <Hourglass aria-hidden className="size-4 text-muted-foreground" />
        <h2 className="text-sm font-medium text-foreground">Awaiting platform approval</h2>
      </div>
      <ul className="stack-sm">
        {requests.map((r) => (
          <li className="flex flex-wrap items-center justify-between gap-2" key={r.id}>
            <div className="min-w-0">
              <p className="text-sm text-foreground">{summarizeChangeRequest(r)}</p>
              <p className="text-xs text-muted-foreground">
                Requested {formatLastActive(r.created_at)} by {r.requested_by.name}
              </p>
            </div>
            <CancelChangeRequestButton orgId={orgId} requestId={r.id} />
          </li>
        ))}
      </ul>
    </section>
  );
}
