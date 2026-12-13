import type { Metadata } from "next";
import { notFound } from "next/navigation";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { AuditLogEntry } from "@/components/shared/audit-log-entry";
import { UserLink } from "@/components/shared/user-link";
import { getAuditLogs } from "@/lib/orgs/server";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";

export const dynamic = "force-dynamic";

const PAGE_SIZE = 25;

export const metadata: Metadata = {
  title: "Audit Log · Organization Settings",
};


export default async function AuditLogPage({
  searchParams,
}: {
  searchParams: Promise<{ offset?: string }>;
}) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_AUDIT_LOG)) {
    notFound();
  }

  const { offset: rawOffset } = await searchParams;
  const offset = Math.max(0, Number(rawOffset) || 0);
  const { entries: logs, total } = await getAuditLogs(offset, PAGE_SIZE);

  return (
    <div className="space-y-6">
      <div className="card-base p-6">
        <div className="flex-between mb-6">
          <div>
            <h2 className="subsection-title text-foreground">Audit Log</h2>
            <p className="text-sm text-muted-foreground">
              A record of all actions taken within your organization.
            </p>
          </div>
        </div>

        {logs.length === 0 ? (
          <div className="empty-state py-12">
            <p className="text-sm text-muted-foreground">No audit events recorded yet.</p>
          </div>
        ) : (
          <div>
            {logs.map((log) => (
              <AuditLogEntry
                action={log.action}
                actor={
                  log.actor_id ? (
                    <UserLink className="font-medium text-foreground" userId={log.actor_id}>
                      {log.actor_name ?? log.actor_email ?? log.actor_id.slice(0, 8)}
                    </UserLink>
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

            <div className="flex justify-center gap-2 pt-4">
              {offset > 0 && (
                <Button asChild variant="outline">
                  <Link href={`?offset=${Math.max(0, offset - PAGE_SIZE)}`}>Newer</Link>
                </Button>
              )}
              {offset + PAGE_SIZE < total && (
                <Button asChild variant="outline">
                  <Link href={`?offset=${offset + PAGE_SIZE}`}>Older</Link>
                </Button>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
