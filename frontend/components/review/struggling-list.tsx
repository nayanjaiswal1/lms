import type { SRSCard } from "@/lib/server/srs";

interface StrugglingListProps {
  cards: SRSCard[];
}

export function StrugglingList({ cards }: StrugglingListProps) {
  if (cards.length === 0) return null;
  return (
    <section aria-labelledby="struggling-title" className="card-base flex flex-col gap-3 p-5">
      <h2 className="subsection-title" id="struggling-title">Struggling</h2>
      <ul className="flex flex-col gap-2">
        {cards.map((c) => (
          <li key={c.id} className="flex items-start justify-between gap-3 text-sm">
            <span className="min-w-0 flex-1 truncate">{c.front}</span>
            <span className="shrink-0 tabular-nums text-muted-foreground">failed {c.lapses} times</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
