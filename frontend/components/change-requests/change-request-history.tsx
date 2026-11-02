import { Badge } from "@/components/ui/badge";
import { summarizeChangeRequest, type ChangeRequest, type ChangeRequestStatus } from "@/lib/change-requests";
import { formatLastActive } from "@/lib/mentoring/format";

const STATUS_LABEL: Record<ChangeRequestStatus, string> = {
  pending: "Pending",
  approved: "Approved",
  rejected: "Rejected",
  cancelled: "Cancelled",
};

interface ChangeRequestHistoryProps {
  /** Already-decided requests, newest first. */
  requests: ChangeRequest[];
  /** Prefix each row with the organisation (platform inbox). */
  showOrg?: boolean;
  /** Section heading; null for a page that already has one. */
  heading?: string | null;
}

/** Recent decisions, including the platform team's note on a rejection. */
export function ChangeRequestHistory({ requests, showOrg = false, heading = "Recent decisions" }: ChangeRequestHistoryProps) {
  if (requests.length === 0) return null;
  return (
    <section aria-label="Recent decisions" className="stack-sm">
      {heading && <h2 className="text-sm font-medium text-foreground">{heading}</h2>}
      <ul className="stack-sm">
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
