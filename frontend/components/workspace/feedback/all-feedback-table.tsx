import { formatDate } from "@/lib/tickets/format";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { PeerFeedbackRow } from "@/lib/workspace/types";

export function AllFeedbackTable({ rows }: { rows: PeerFeedbackRow[] }) {
  if (rows.length === 0) return <p className="text-sm text-muted-foreground">No ratings submitted yet.</p>;

  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="whitespace-nowrap text-start text-xs text-muted-foreground">
            <th className="pb-2">From</th>
            <th className="pb-2">To</th>
            <th className="pb-2">Rating</th>
            <th className="pb-2">Comment</th>
            <th className="pb-2">Date</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr className="whitespace-nowrap border-t border-border" key={i}>
              <td className="py-2">{row.from_user.name}</td>
              <td className="py-2">{row.to_user.name}</td>
              <td className="py-2">{row.rating} / 5</td>
              <td className="max-w-xs whitespace-normal py-2 text-muted-foreground">{row.comment ?? "—"}</td>
              <td className="py-2 text-muted-foreground">{formatDate(row.created_at)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </ResponsiveTable>
  );
}
