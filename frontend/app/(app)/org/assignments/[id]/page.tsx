import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Download } from "lucide-react";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { formatDue, STATE_LABEL } from "@/lib/orgs/assignments";
import { getAssignment, getAssignmentRecipients } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";

import { ScheduleForm } from "./schedule-form";

export const dynamic = "force-dynamic";

export const metadata: Metadata = { title: "Assignment report" };

type SearchParams = Promise<Record<string, string | string[] | undefined>>;

export default async function AssignmentReportPage({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>;
  searchParams: SearchParams;
}) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ASSIGNMENTS)) notFound();

  const [{ id }, sp] = await Promise.all([params, searchParams]);
  const cursor = typeof sp.cursor === "string" && sp.cursor ? sp.cursor : undefined;
  const [a, page] = await Promise.all([getAssignment(id), getAssignmentRecipients(id, cursor)]);

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description={`${a.assignee_name} · due ${formatDue(a.due_at).toLowerCase()}`}
        title={a.content_title}
      >
        <Button asChild className="touch-target" variant="outline">
          <a download href={`/api/org-assignments/${encodeURIComponent(id)}/export`}>
            <Download aria-hidden className="me-2 h-4 w-4" />
            Export CSV
          </a>
        </Button>
      </PageHeader>

      <dl className="grid-responsive-4 gap-3 text-sm">
        <Stat label="Completed" value={`${a.completed}/${a.recipients}`} />
        <Stat label="In progress" value={a.in_progress} />
        <Stat label="Not started" value={a.not_started} />
        <Stat label="Overdue" tone={a.overdue > 0 ? "bad" : undefined} value={a.overdue} />
      </dl>

      <ScheduleForm assignment={a} backHref={ROUTES.ORG_ASSIGNMENTS} />

      {page.items.length === 0 ? (
        <div className="empty-state py-12">
          <p className="text-sm text-muted-foreground">Nobody is covered by this assignment yet.</p>
        </div>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-start text-muted-foreground">
                <th className="py-2 pe-4 font-medium">Learner</th>
                <th className="py-2 pe-4 font-medium">Status</th>
                <th className="py-2 pe-4 font-medium">Progress</th>
                <th className="py-2 font-medium">Overdue</th>
              </tr>
            </thead>
            <tbody>
              {page.items.map((r) => (
                <tr className="border-t border-border" key={r.user_id}>
                  <td className="py-2 pe-4">
                    <div className="font-medium text-foreground">{r.name}</div>
                    <div className="text-xs text-muted-foreground">{r.email}</div>
                  </td>
                  <td className="py-2 pe-4">{STATE_LABEL[r.state]}</td>
                  <td className="py-2 pe-4 tabular-nums">{r.done}/{r.total}</td>
                  <td className={`py-2 ${r.overdue ? "text-destructive" : "text-muted-foreground"}`}>{r.overdue ? "Overdue" : "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}

      {page.next_cursor && (
        <Button asChild className="self-start" variant="outline">
          <Link href={`${ROUTES.orgAssignment(id)}?cursor=${encodeURIComponent(page.next_cursor)}`}>Next page</Link>
        </Button>
      )}
    </div>
  );
}

function Stat({ label, value, tone }: { label: string; value: string | number; tone?: "bad" }) {
  return (
    <div className="rounded-xl border border-border p-4">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className={`text-2xl font-semibold tabular-nums ${tone === "bad" ? "text-destructive" : ""}`}>{value}</dd>
    </div>
  );
}
