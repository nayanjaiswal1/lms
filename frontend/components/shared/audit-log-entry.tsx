import { formatDateTime } from "@/lib/tickets/format";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { humanizeKey } from "@/lib/humanize";

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function actionTone(action: string): string {
  return /^(delete|remove|revoke|reject|decline)/.test(action) || /\.(deleted|removed|rejected|declined|cleared|yanked|cancelled)$/.test(action)
    ? "badge-destructive"
    : "badge-muted";
}

interface AuditLogEntryProps {
  action: string;
  targetType: string | null;
  targetId: string | null;
  actor: React.ReactNode;
  createdAt: string;
  children?: React.ReactNode;
}

export function AuditLogEntry({ action, targetType, targetId, actor, createdAt, children }: AuditLogEntryProps) {
  return (
    <div className="border-b border-border py-2.5 last:border-0">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
        <Badge className={actionTone(action)} variant="outline">{humanizeKey(action)}</Badge>
        <span className="min-w-0">{actor}</span>
        {targetType && (
          <span className="min-w-0 break-words text-xs text-muted-foreground" title={targetId ?? undefined}>
            {humanizeKey(targetType)}
            {targetId && !UUID_RE.test(targetId) && ` ${targetId}`}
          </span>
        )}
        <time className="ms-auto text-xs text-muted-foreground" dateTime={createdAt}>{formatDateTime(createdAt)}</time>
      </div>
      {children}
    </div>
  );
}
