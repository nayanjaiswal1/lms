import { formatDate } from "@/lib/tickets/format";
import type { ActivityEntry, UserOverview } from "@/app/(app)/users/[id]/types";

interface Props {
  overview: UserOverview;
  roleCount: number;
}

function StatTile({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="card-base p-4">
      <p className="text-2xl font-semibold text-foreground">{value}</p>
      <p className="text-xs text-muted-foreground mt-1">{label}</p>
    </div>
  );
}

function ActivityRow({ entry }: { entry: ActivityEntry }) {
  return (
    <div className="flex items-start gap-3 py-3 border-b border-border last:border-0">
      <div className="min-w-0 flex-1">
        <p className="text-sm font-medium text-foreground truncate">
          {entry.title}
          {(entry.count ?? 0) > 1 && <span className="ms-1.5 text-xs text-muted-foreground">×{entry.count}</span>}
        </p>
        {entry.summary && <p className="text-sm text-muted-foreground mt-0.5 line-clamp-2">{entry.summary}</p>}
      </div>
      <span className="shrink-0 text-xs text-muted-foreground whitespace-nowrap">
        {formatDate(entry.occurred_at)}
      </span>
    </div>
  );
}

export function OverviewTab({ overview, roleCount }: Props) {
  return (
    <div className="space-y-6">
      <div className="grid-stats">
        <StatTile label="Courses enrolled" value={overview.enrollments.length} />
        <StatTile label="RBAC roles" value={roleCount} />
      </div>

      <div className="card-base p-6">
        <h3 className="subsection-title text-foreground mb-2">Recent activity</h3>
        {overview.recent_activity.length === 0 ? (
          <p className="text-sm text-muted-foreground">No recorded activity yet.</p>
        ) : (
          <div>
            {overview.recent_activity.map((entry) => (
              <ActivityRow entry={entry} key={entry.key} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
