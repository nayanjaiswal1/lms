import { Badge } from "@/components/ui/badge";

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

type BadgeVariant = "default" | "secondary" | "destructive" | "outline";

function actionBadgeVariant(action: string): BadgeVariant {
  if (/^(create|invite|approve|grant)/.test(action) || /\.(created|approved|added|set|saved|imported)$/.test(action)) return "default";
  if (/^(delete|remove|revoke|reject|decline)/.test(action) || /\.(deleted|removed|rejected|declined|cleared|yanked|cancelled)$/.test(action)) return "destructive";
  if (/^(update|patch)/.test(action) || action.endsWith(".updated")) return "secondary";
  return "outline";
}

function formatRelativeTime(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const seconds = Math.floor(diff / 1000);
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days}d ago`;
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
}

/** "org_feature.set" / "user_tier_changed" → "Org Feature Set" / "User Tier Changed". */
export function auditActionLabel(action: string): string {
  return action.replace(/[_.]/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());
}

interface AuditLogEntryProps {
  action: string;
  targetType: string | null;
  targetId: string | null;
  /** The actor, already rendered (a profile link on the org page, plain text on the platform page). */
  actor: React.ReactNode;
  createdAt: string;
  /** Extra detail under the row, e.g. the before/after state. */
  children?: React.ReactNode;
}

/** One timeline row of an audit log; shared by the org and platform audit pages. */
export function AuditLogEntry({ action, targetType, targetId, actor, createdAt, children }: AuditLogEntryProps) {
  return (
    <div className="flex gap-4 border-b border-border py-4 last:border-0">
      <div className="flex shrink-0 flex-col items-center gap-1 pt-0.5">
        <div className="mt-1 h-2 w-2 rounded-full bg-border" />
        <div className="w-px flex-1 bg-border" />
      </div>

      <div className="min-w-0 flex-1 pb-2">
        <div className="mb-1 flex flex-wrap items-center gap-2">
          <Badge variant={actionBadgeVariant(action)}>{auditActionLabel(action)}</Badge>
          {targetType && (
            <span className="min-w-0 text-xs text-muted-foreground">
              {targetType}
              {targetId && <span className="ml-1 break-all font-mono text-foreground">#{UUID_RE.test(targetId) ? targetId.slice(0, 8) : targetId}</span>}
            </span>
          )}
        </div>

        <div className="mt-1 flex flex-wrap items-center gap-3">
          <span className="text-xs text-muted-foreground">Actor: {actor}</span>
          <time className="text-xs text-muted-foreground" dateTime={createdAt} title={new Date(createdAt).toLocaleString()}>
            {formatRelativeTime(createdAt)}
          </time>
        </div>
        {children}
      </div>
    </div>
  );
}
