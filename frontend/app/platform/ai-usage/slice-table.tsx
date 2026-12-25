import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { formatCount, formatUsd, type AiUsageSlice } from "@/lib/platform-ai-usage";

export function SliceTable({ label, rows }: { label: string; rows: AiUsageSlice[] }) {
  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
            <th className="pb-2 pe-6 font-medium">{label}</th>
            <th className="pb-2 pe-6 text-end font-medium">Calls</th>
            <th className="pb-2 pe-6 text-end font-medium">Tokens in / out</th>
            <th className="pb-2 pe-6 text-end font-medium">Failed</th>
            <th className="pb-2 pe-6 text-end font-medium">Avg latency</th>
            <th className="pb-2 text-end font-medium">Cost</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr className="whitespace-nowrap border-b border-border last:border-0" key={r.key}>
              <td className="py-3 pe-6 font-mono text-xs">{r.name}</td>
              <td className="py-3 pe-6 text-end tabular-nums">{formatCount(r.calls)}</td>
              <td className="py-3 pe-6 text-end tabular-nums">
                {formatCount(r.input_tokens)} / {formatCount(r.output_tokens)}
              </td>
              <td className="py-3 pe-6 text-end tabular-nums">{formatCount(r.failures)}</td>
              <td className="py-3 pe-6 text-end tabular-nums">{r.avg_latency_ms} ms</td>
              <td className="py-3 text-end font-medium tabular-nums">{formatUsd(r.cost_micros)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </ResponsiveTable>
  );
}
