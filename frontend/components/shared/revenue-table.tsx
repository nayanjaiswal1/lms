import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { CourseRevenue } from "@/lib/orgs/reports";

interface RevenueTableProps {
  rows: CourseRevenue[];
  showInstructor?: boolean;
}

export function RevenueTable({ rows, showInstructor = false }: RevenueTableProps) {
  if (rows.length === 0) return <p className="text-sm text-muted-foreground">No sales in this period.</p>;
  const headings = ["Course", ...(showInstructor ? ["Instructor"] : []), "Sales", "Gross", "Refunds", "Net", showInstructor ? "Instructor share" : "Your share", "Paid out", "In progress", "Not paid yet"];
  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="text-start text-muted-foreground">
            {headings.map((h) => (
              <th className="py-2 pe-4 font-medium" key={h} scope="col">{h}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr className="border-t border-border tabular-nums" key={`${r.course_id}-${r.currency}`}>
              <td className="py-2 pe-4">{r.course}</td>
              {showInstructor && <td className="py-2 pe-4">{r.instructor || "—"}</td>}
              <td className="py-2 pe-4">{r.sales}</td>
              <td className="py-2 pe-4">{formatMoney(r.gross_cents, r.currency)}</td>
              <td className="py-2 pe-4">{formatMoney(r.refund_cents, r.currency)} ({r.refunds})</td>
              <td className="py-2 pe-4 font-medium">{formatMoney(r.net_cents, r.currency)}</td>
              <td className="py-2 pe-4">{formatMoney(r.share_cents, r.currency)}</td>
              <td className="py-2 pe-4">{formatMoney(r.paid_cents, r.currency)}</td>
              <td className="py-2 pe-4">{formatMoney(r.paying_cents, r.currency)}</td>
              <td className="py-2 pe-4">{formatMoney(r.unpaid_cents, r.currency)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </ResponsiveTable>
  );
}
