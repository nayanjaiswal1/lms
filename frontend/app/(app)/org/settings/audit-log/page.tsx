import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { AuditLogEntry } from "@/components/shared/audit-log-entry";
import { getAuditLogActions, getAuditLogs } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { AuditLogFilters } from "@/app/(app)/org/settings/audit-log/audit-log-filters";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";

export const dynamic = "force-dynamic";

const PAGE_SIZE = 25;

export const metadata: Metadata = {
  title: "Audit log · Organization settings",
};


export default async function AuditLogPage({
  searchParams,
}: {
  searchParams: Promise<{ offset?: string; action?: string; actor?: string }>;
}) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_AUDIT_LOG)) {
    permissionDenied();
  }

  const { offset: rawOffset, action, actor } = await searchParams;
  const offset = Math.max(0, Number(rawOffset) || 0);
  const [{ entries: logs, total }, actions] = await Promise.all([
    getAuditLogs(offset, PAGE_SIZE, { action, actor_id: actor }),
    getAuditLogActions(),
  ]);
  const pageHref = (n: number) =>
    `?${new URLSearchParams({ ...(action ? { action } : {}), ...(actor ? { actor } : {}), offset: String(n) })}`;
  const actorHref = (id: string) => `${ROUTES.ORG_SETTINGS_AUDIT}?${new URLSearchParams({ ...(action ? { action } : {}), actor: id })}`;
  const actorRow = actor ? logs.find((l) => l.actor_id === actor) : undefined;
  const actorName = actorRow ? (actorRow.actor_name ?? actorRow.actor_email ?? null) : null;

  return (
    <div className="space-y-6">
      <div className="card-base">
        <div className="flex-between mb-6">
          <div>
            <h2 className="subsection-title text-foreground">Audit log</h2>
            <p className="text-sm text-muted-foreground">
              Every change made within your organization. Click a person to see only their actions.
            </p>
          </div>
        </div>

        <div className="mb-4">
          <AuditLogFilters actions={actions} actorName={actorName} />
        </div>

        {logs.length === 0 ? (
          <div className="empty-state py-12">
            <p className="text-sm text-muted-foreground">
              {action || actor ? "No audit events match these filters." : "No audit events recorded yet."}
            </p>
          </div>
        ) : (
          <div>
            {logs.map((log) => (
              <AuditLogEntry
                action={log.action}
                actor={
                  log.actor_id ? (
                    <Link
                      className="font-medium text-foreground hover:underline"
                      href={actorHref(log.actor_id)}
                      title="Show only this person's actions"
                    >
                      {log.actor_name ?? log.actor_email ?? log.actor_id.slice(0, 8)}
                    </Link>
                  ) : (
                    <span className="font-medium text-foreground">System</span>
                  )
                }
                createdAt={log.created_at}
                key={log.id}
                targetId={log.entity_id}
                targetType={log.entity_type}
              />
            ))}

            <div className="flex flex-wrap items-center justify-center gap-3 pt-4">
              <span className="text-sm text-muted-foreground">{offset + 1} to {offset + logs.length} of {total}</span>
              {offset > 0 && (
                <Button asChild variant="outline">
                  <Link href={pageHref(Math.max(0, offset - PAGE_SIZE))}>Newer</Link>
                </Button>
              )}
              {offset + PAGE_SIZE < total && (
                <Button asChild variant="outline">
                  <Link href={pageHref(offset + PAGE_SIZE)}>Older</Link>
                </Button>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
