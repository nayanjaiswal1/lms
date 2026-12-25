import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { summarizeChangeRequest, type ChangeRequest, type ChangeRequestStatus } from "@/lib/change-requests";
import { formatLastActive } from "@/lib/mentoring/format";

const STATUS_LABEL: Record<ChangeRequestStatus, string> = {
  pending: "Pending",
  approved: "Approved",
  rejected: "Rejected",
  cancelled: "Cancelled",
};

interface ChangeRequestHistoryProps {
  requests: ChangeRequest[];
  showOrg?: boolean;
  heading?: string | null;
}

export function ChangeRequestHistory({ requests, showOrg = false, heading = "Recent decisions" }: ChangeRequestHistoryProps) {
  if (requests.length === 0) return null;
  return (
    <section aria-label="Recent decisions" className="space-y-3">
      {heading && <h2 className="text-sm font-medium text-foreground">{heading}</h2>}
      <ul className="list-stack">
        {requests.map((r) => (
          <li className="card-base p-4" key={r.id}>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="min-w-0 text-sm text-foreground">{showOrg ? `${r.org_name}: ` : ""}{summarizeChangeRequest(r)}</p>
              <Badge variant={r.status === "approved" ? "default" : "outline"}>{STATUS_LABEL[r.status]}</Badge>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {r.decided_at ? `Decided ${formatLastActive(r.decided_at)}` : `Requested ${formatLastActive(r.created_at)}`}
              {r.decided_by ? ` by ${r.decided_by.name}` : ""}
            </p>
            {r.decision_note && <p className="mt-2 whitespace-pre-line text-sm text-foreground">{r.decision_note}</p>}
          </li>
        ))}
      </ul>
    </section>
  );
}
