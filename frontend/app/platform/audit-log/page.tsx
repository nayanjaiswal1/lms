import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { AuditLogEntry } from "@/components/shared/audit-log-entry";
import { PageHeader } from "@/components/shared/page-header";
import { AUDIT_FILTER_KEYS, type PlatformAuditFilters } from "@/lib/platform-audit";
import ROUTES from "@/lib/routes";
import { requirePlatformOwner } from "@/lib/server/auth";
import { getPlatformAuditActions, getPlatformAuditLog } from "@/lib/server/platform-audit";
import { AuditFilters } from "./audit-filters";
import { AuditStateDiff } from "./audit-state-diff";

export const metadata: Metadata = { title: "Audit log — Platform Console" };
// Reads the signed-in owner's live audit trail; the image build has no backend to prerender against.
export const dynamic = "force-dynamic";

type SearchParams = Partial<Record<(typeof AUDIT_FILTER_KEYS)[number] | "cursor", string>>;

export default async function PlatformAuditLogPage({ searchParams }: { searchParams: Promise<SearchParams> }) {
  await requirePlatformOwner();
  const params = await searchParams;
  const filters: PlatformAuditFilters = { ...params };
  const [page, actions] = await Promise.all([getPlatformAuditLog(filters), getPlatformAuditActions()]);

  const nextQuery = new URLSearchParams();
  for (const key of AUDIT_FILTER_KEYS) {
    const value = params[key];
    if (value) nextQuery.set(key, value);
  }
  if (page.next_cursor) nextQuery.set("cursor", page.next_cursor);
  const backQuery = new URLSearchParams(Array.from(nextQuery).filter(([key]) => key !== "cursor"));

  return (
    <div className="page-container">
      <PageHeader
        description="Every change platform staff make to plans, pricing, features, jobs, access and staff. Newest first."
        title="Audit log"
      />
      <div className="mt-6">
        <AuditFilters actions={actions} />
      </div>

      <section className="card-base mt-6 p-5">
        {page.items.length === 0 ? (
          <p className="empty-state">No audit events match.</p>
        ) : (
          page.items.map((row) => (
            <AuditLogEntry
              action={row.action}
              actor={
                <Link
                  className="font-medium text-foreground hover:underline"
                  href={`${ROUTES.PLATFORM_AUDIT_LOG}?actor=${row.actor_id}`}
                  title="Show only this person's actions"
                >
                  {row.actor_name ?? row.actor_email ?? row.actor_id.slice(0, 8)}
                </Link>
              }
              createdAt={row.created_at}
              key={row.id}
              targetId={row.target_id}
              targetType={row.target_type}
            >
              <AuditStateDiff after={row.after_state} before={row.before_state} />
            </AuditLogEntry>
          ))
        )}
        <div className="flex justify-center gap-2 pt-4">
          {params.cursor && (
            <Button asChild variant="outline">
              <Link href={`${ROUTES.PLATFORM_AUDIT_LOG}?${backQuery.toString()}`}>Back to newest</Link>
            </Button>
          )}
          {page.next_cursor && (
            <Button asChild variant="outline">
              <Link href={`${ROUTES.PLATFORM_AUDIT_LOG}?${nextQuery.toString()}`}>Older</Link>
            </Button>
          )}
        </div>
      </section>
    </div>
  );
}
