import { formatDateTime } from "@/lib/tickets/format";
import type { ViewAsHistoryEntry } from "@/lib/view-as";

/** Past times platform support viewed this account read-only. Hidden when there are none. */
export function ViewAsHistoryCard({ entries }: { entries: ViewAsHistoryEntry[] }) {
  if (entries.length === 0) return null;
  return (
    <section aria-labelledby="view-as-heading" className="card-base space-y-5 p-6">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="view-as-heading">
          Support access
        </h2>
        <p className="text-sm text-muted-foreground">
          Platform support can view your account read-only to help with a problem. They cannot change anything. Each view
          is limited to 30 minutes and recorded here.
        </p>
      </div>
      <ul className="divide-y divide-border">
        {entries.map((e) => (
          <li className="py-3 text-sm" key={e.id}>
            <p className="font-medium">
              {formatDateTime(e.started_at)} {e.open ? "· in progress" : `to ${formatDateTime(e.ended_at)}`}
            </p>
            <p className="break-words text-muted-foreground">{e.reason}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}
