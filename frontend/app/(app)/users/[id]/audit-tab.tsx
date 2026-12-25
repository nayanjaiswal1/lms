import { formatDateTime } from "@/lib/tickets/format";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { UserLink } from "@/components/shared/user-link";
import type { AuditEntry, SecurityEvent } from "@/app/(app)/users/[id]/types";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { humanizeKey } from "@/lib/humanize";
import { ipNetwork } from "@/lib/ip-network";

const ACTION_BADGE: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  "role.create": "default",
  "user.role.assign": "default",
  "user.role.revoke": "destructive",
  "user.permission.grant": "default",
  "user.permission.revoke": "destructive",
  "user.status.update": "outline",
  "user.role.switch": "outline",
};

export function AuditTab({ entries, userId, securityEvents }: { entries: AuditEntry[]; userId: string; securityEvents: SecurityEvent[] }) {
  return (
    <div className="space-y-8">
      <AdminActions entries={entries} userId={userId} />
      <SecurityEvents events={securityEvents} />
    </div>
  );
}

function SecurityEvents({ events }: { events: SecurityEvent[] }) {
  return (
    <section>
      <h2 className="section-title mb-3">Sign-in and account security</h2>
      {events.length === 0 ? (
        <p className="text-sm text-muted-foreground">No security events recorded.</p>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-start text-muted-foreground whitespace-nowrap">
                <th className="pb-2 pe-4 font-medium">When</th>
                <th className="pb-2 pe-4 font-medium">Event</th>
                <th className="pb-2 font-medium">IP network</th>
              </tr>
            </thead>
            <tbody>
              {events.map((e) => (
                <tr className="whitespace-nowrap border-b border-border last:border-0" key={`${e.created_at}-${e.event}`}>
                  <td className="py-3 pe-4 text-muted-foreground">{formatDateTime(e.created_at)}</td>
                  <td className="py-3 pe-4"><Badge variant="outline">{e.event}</Badge></td>
                  <td className="py-3 text-xs text-muted-foreground">{e.ip ? ipNetwork(e.ip) : "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </section>
  );
}

function AdminActions({ entries, userId }: { entries: AuditEntry[]; userId: string }) {
  if (entries.length === 0) {
    return (
      <div className="empty-state">
        <p>No admin changes to this user and no actions by them yet.</p>
      </div>
    );
  }

  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-start text-muted-foreground whitespace-nowrap">
            <th className="pb-2 pe-4 font-medium">When</th>
            <th className="pb-2 pe-4 font-medium">Action</th>
            <th className="pb-2 font-medium">Done by</th>
          </tr>
        </thead>
        <tbody>
          {entries.map((e) => (
            <tr className="whitespace-nowrap border-b border-border last:border-0 align-top" key={e.id}>
              <td className="py-3 pe-4 text-muted-foreground whitespace-nowrap">
                {formatDateTime(e.created_at)}
              </td>
              <td className="py-3 pe-4 whitespace-nowrap">
                <Badge variant={ACTION_BADGE[e.action] ?? "outline"}>{humanizeKey(e.action)}</Badge>
                {e.diff && (
                  <details className="mt-1.5">
                    <summary className="cursor-pointer text-xs text-primary">diff</summary>
                    <pre className="mt-1 max-w-md whitespace-pre-wrap break-all rounded-md bg-muted p-2 text-xs text-muted-foreground">
                      {JSON.stringify(e.diff, null, 2)}
                    </pre>
                  </details>
                )}
              </td>
              <td className="py-3 text-muted-foreground text-xs whitespace-nowrap">
                {e.actor_id === userId ? (
                  <span>This user</span>
                ) : e.actor_id ? (
                  <UserLink className="hover:text-foreground hover:underline" userId={e.actor_id}>
                    <span title={e.actor_id}>{e.actor_name ?? e.actor_email ?? e.actor_id}</span>
                  </UserLink>
                ) : (
                  <span className="italic">system</span>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </ResponsiveTable>
  );
}
