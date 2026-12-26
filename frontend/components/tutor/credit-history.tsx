import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { UndoPaymentButton } from "@/components/tutor/undo-payment-button";
import type { LedgerEntry } from "@/lib/server/sessions";
import { LEDGER_REASON_LABEL } from "@/lib/sessions/ledger";
import { formatDate } from "@/lib/tickets/format";
import { cn } from "@/lib/utils";

interface CreditHistoryProps {
  entries: LedgerEntry[];
  timeZone: string | undefined;
  undoFor?: string;
}

export function CreditHistory({ entries, timeZone, undoFor }: CreditHistoryProps) {
  if (entries.length === 0) return <p className="text-sm text-muted-foreground">No payments or classes used yet.</p>;
  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
            <th className="pb-2 pe-6 text-start font-medium">Date</th>
            <th className="pb-2 pe-6 text-start font-medium">What</th>
            <th className="pb-2 pe-6 text-start font-medium">Money</th>
            <th className="pb-2 pe-6 text-start font-medium">Classes</th>
            <th className="pb-2 pe-6 text-start font-medium">Note</th>
            {undoFor && <th className="pb-2"><span className="sr-only">Actions</span></th>}
          </tr>
        </thead>
        <tbody>
          {entries.map((e) => (
            <tr className="border-b border-border last:border-0" key={e.id}>
              <td className="whitespace-nowrap py-3 pe-6 text-muted-foreground">{formatDate(e.created_at, undefined, timeZone)}</td>
              <td className="whitespace-nowrap py-3 pe-6">{LEDGER_REASON_LABEL[e.reason]}</td>
              <td className="whitespace-nowrap py-3 pe-6 tabular-nums">{e.amount_cents !== null && e.currency ? formatMoney(e.amount_cents, e.currency) : "—"}</td>
              <td className={cn("py-3 pe-6 font-medium tabular-nums", e.delta >= 0 ? "text-success" : "text-destructive")}>{e.delta > 0 ? `+${e.delta}` : e.delta}</td>
              <td className="min-w-0 max-w-64 py-3 pe-6 text-muted-foreground">{e.note ?? "—"}</td>
              {undoFor && (
                <td className="py-1 text-end">
                  {e.amount_cents !== null && e.amount_cents > 0 && e.currency && (
                    <UndoPaymentButton amountCents={e.amount_cents} amountText={formatMoney(e.amount_cents, e.currency)} credits={e.delta} studentId={undoFor} />
                  )}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </ResponsiveTable>
  );
}
