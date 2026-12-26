"use client";

import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ReasonActionButton } from "@/components/platform/reason-action-button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { suppressionReasonLabel, type EmailSuppression } from "@/lib/platform-email";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadMoreSuppressionsAction, removeSuppressionAction } from "./actions";
import { EmailText } from "@/components/shared/email-text";

interface SuppressionsTableProps {
  page: Page<EmailSuppression>;
  query: string;
}

export function SuppressionsTable({ page, query }: SuppressionsTableProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) => loadMoreSuppressionsAction(query, cursor));

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
              <th className="pb-2 pe-6 font-medium">Address</th>
              <th className="pb-2 pe-6 font-medium">Reason</th>
              <th className="pb-2 pe-6 font-medium">Scope</th>
              <th className="pb-2 pe-6 font-medium">Added</th>
              <th className="pb-2 font-medium"><span className="sr-only">Actions</span></th>
            </tr>
          </thead>
          <tbody>
            {items.map((s) => (
              <tr className="border-b border-border align-top last:border-0 hover:bg-muted/50" key={s.id}>
                <td className="min-w-0 break-all py-3 pe-6 font-medium"><EmailText email={s.email} /></td>
                <td className="whitespace-nowrap py-3 pe-6">{suppressionReasonLabel(s.reason)}</td>
                <td className="whitespace-nowrap py-3 pe-6 text-muted-foreground">{s.org_name ?? "All organizations"}</td>
                <td className="whitespace-nowrap py-3 pe-6 text-muted-foreground">{formatDateTime(s.created_at)}</td>
                <td className="py-3">
                  <ReasonActionButton
                    action={() => removeSuppressionAction(s.id)}
                    description={`${s.email} will receive email again. Do this only if the ${suppressionReasonLabel(s.reason).toLowerCase()} was wrong.`}
                    destructive
                    label="Remove"
                    successMessage="Suppression removed."
                    title="Remove this suppression?"
                  />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
