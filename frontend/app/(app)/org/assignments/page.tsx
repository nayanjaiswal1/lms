import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { formatDue } from "@/lib/orgs/assignments";
import { getAssignmentOptions, getAssignments } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";

import { AssignForm } from "./assign-form";

export const dynamic = "force-dynamic";

export const metadata: Metadata = { title: "Assignments" };

type SearchParams = Promise<Record<string, string | string[] | undefined>>;

export default async function AssignmentsPage({ searchParams }: { searchParams: SearchParams }) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ASSIGNMENTS)) notFound();

  const sp = await searchParams;
  const cursor = typeof sp.cursor === "string" && sp.cursor ? sp.cursor : undefined;
  const [options, page] = await Promise.all([getAssignmentOptions(), getAssignments(cursor)]);

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description="Assign a course or path to groups or people, with an optional due date. They are enrolled straight away, and reminded before it is due."
        title="Assignments"
      />

      <AssignForm options={options} />

      {page.items.length === 0 ? (
        <div className="empty-state py-12">
          <p className="text-sm text-muted-foreground">Nothing is assigned yet.</p>
        </div>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-muted-foreground">
                <th className="py-2 pr-4 font-medium">Content</th>
                <th className="py-2 pr-4 font-medium">Assigned to</th>
                <th className="py-2 pr-4 font-medium">Due</th>
                <th className="py-2 pr-4 font-medium">Completed</th>
                <th className="py-2 pr-4 font-medium">In progress</th>
                <th className="py-2 pr-4 font-medium">Overdue</th>
                <th className="py-2 font-medium" />
              </tr>
            </thead>
            <tbody>
              {page.items.map((a) => (
                <tr className="border-t border-border" key={a.id}>
                  <td className="py-2 pr-4">
                    <div className="font-medium text-foreground">{a.content_title}</div>
                    <div className="text-xs capitalize text-muted-foreground">{a.content_type}</div>
                  </td>
                  <td className="py-2 pr-4">
                    {a.assignee_name}
                    <span className="text-xs text-muted-foreground"> · {a.recipients} {a.recipients === 1 ? "person" : "people"}</span>
                  </td>
                  <td className="py-2 pr-4">{formatDue(a.due_at)}</td>
                  <td className="py-2 pr-4 tabular-nums">{a.completed}/{a.recipients}</td>
                  <td className="py-2 pr-4 tabular-nums">{a.in_progress}</td>
                  <td className={`py-2 pr-4 tabular-nums ${a.overdue > 0 ? "text-destructive" : ""}`}>{a.overdue}</td>
                  <td className="py-2 text-right">
                    <Link className="text-primary hover:underline" href={ROUTES.orgAssignment(a.id)}>Report</Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}

      {page.next_cursor && (
        <Button asChild className="self-start" variant="outline">
          <Link href={`${ROUTES.ORG_ASSIGNMENTS}?cursor=${encodeURIComponent(page.next_cursor)}`}>Next page</Link>
        </Button>
      )}
    </div>
  );
}
