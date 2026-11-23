import { Badge } from "@/components/ui/badge";
import { hasDate } from "@/lib/learning/notebook";
import { formatDate } from "@/lib/tickets/format";
import type { ConceptDetail } from "@/lib/server/concepts";

const TREND_BADGE = { worsening: "badge-warning", improving: "badge-success", stable: "badge-muted" } as const;

/** What the learner's other work says about the concept: due revisions, mistakes, and attempts per Claude client. */
export function ConceptRail({ detail }: { detail: ConceptDetail }) {
  return (
    <aside className="flex min-w-0 flex-col gap-4">
      <section className="card-base p-4">
        <h2 className="section-title">Revision due</h2>
        {detail.due.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nothing due.</p>
        ) : (
          <ul className="mt-2 flex flex-col gap-1.5 text-sm">
            {detail.due.map((p) => (
              <li className="flex justify-between gap-2" key={p.point_key}>
                <span className="min-w-0 truncate">{p.label}</span>
                {hasDate(p.due_at) && <span className="shrink-0 text-muted-foreground">{formatDate(p.due_at)}</span>}
              </li>
            ))}
          </ul>
        )}
      </section>
      <section className="card-base p-4">
        <h2 className="section-title">Mistakes</h2>
        {detail.mistakes.length === 0 ? (
          <p className="text-sm text-muted-foreground">No mistakes logged.</p>
        ) : (
          <ul className="mt-2 flex flex-col gap-2 text-sm">
            {detail.mistakes.map((m) => (
              <li className="flex items-start justify-between gap-2" key={`${m.point}:${m.err_sig}`}>
                <span className="min-w-0 break-words">
                  {m.label} <span className="text-muted-foreground">x{m.count}</span>
                </span>
                <Badge className={TREND_BADGE[m.trend]}>{m.trend}</Badge>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section className="card-base p-4">
        <h2 className="section-title">Attempts by client</h2>
        {detail.clients.length === 0 ? (
          <p className="text-sm text-muted-foreground">No attempts yet.</p>
        ) : (
          <ul className="mt-2 flex flex-col gap-2 text-sm">
            {detail.clients.map((c) => (
              <li className="flex justify-between gap-2" key={c.client}>
                <span className="min-w-0 truncate">{c.client || "Unknown client"}</span>
                <span className="shrink-0 text-muted-foreground">
                  {c.attempts} tries, {Math.round(c.hit_rate * 100)}% right, level {c.level}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </aside>
  );
}
