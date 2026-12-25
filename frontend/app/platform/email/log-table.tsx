"use client";

import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ReasonActionButton } from "@/components/platform/reason-action-button";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { emailCategoryLabel, emailStatusLabel, emailStatusVariant, type PlatformEmail } from "@/lib/platform-email";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadMoreEmailLogAction, resendEmailAction } from "./actions";
import { EmailText } from "@/components/shared/email-text";

interface LogTableProps {
  page: Page<PlatformEmail>;
  query: string;
}

export function LogTable({ page, query }: LogTableProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) => loadMoreEmailLogAction(query, cursor));

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
              <th className="pb-2 pe-6 font-medium">Recipient</th>
              <th className="pb-2 pe-6 font-medium">Email</th>
              <th className="pb-2 pe-6 font-medium">Org</th>
              <th className="pb-2 pe-6 font-medium">Queued</th>
              <th className="pb-2 pe-6 font-medium">Status</th>
              <th className="pb-2 font-medium"><span className="sr-only">Actions</span></th>
            </tr>
          </thead>
          <tbody>
            {items.map((e) => (
              <tr className="border-b border-border align-top last:border-0 hover:bg-muted/50" key={e.id}>
                <td className="min-w-0 break-all py-3 pe-6 font-medium"><EmailText email={e.to_email} /></td>
                <td className="min-w-0 py-3 pe-6">
                  <p>{e.subject || e.template_key}</p>
                  <p className="mt-0.5 text-xs text-muted-foreground">{emailCategoryLabel(e.category)}</p>
                  {e.error && <p className="mt-1 break-words text-xs text-destructive">{e.error}</p>}
                </td>
                <td className="whitespace-nowrap py-3 pe-6 text-muted-foreground">{e.org_name ?? "—"}</td>
                <td className="whitespace-nowrap py-3 pe-6 text-muted-foreground">{formatDateTime(e.created_at)}</td>
                <td className="py-3 pe-6"><Badge variant={emailStatusVariant(e.status)}>{emailStatusLabel(e.status)}</Badge></td>
                <td className="py-3">
                  {e.resendable && (
                    <ReasonActionButton
                      action={() => resendEmailAction(e.id)}
                      description={`Queue the email to ${e.to_email} again. It goes through the same checks, including the suppression list.`}
                      label="Resend"
                      successMessage="Email queued to send again."
                      title="Resend this email?"
                    />
                  )}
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
